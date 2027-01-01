package commands

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/disgoorg/disgo/discord"
	"github.com/kn-lim/chattingway/v3/gameserver"
)

const (
	adminRoleID  = "111"
	memberRoleID = "222"
)

// fakeCloud stands in for Discord, AWS, and Cloudflare.
type fakeCloud struct {
	hostState string
	// output and failed are the result of each RCON command.
	output string
	failed bool

	shell    []string // shell commands that ran on the Host
	messages []string // messages that the handler sent to Discord
	requests []string // paths of all Discord requests
	stopped  bool
}

func (f *fakeCloud) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch target := r.Header.Get("X-Amz-Target"); {
	case strings.HasPrefix(r.URL.Path, "/zones/"):
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = io.WriteString(w, `{"success":true,"result":[]}`)
			return
		}
		_, _ = io.WriteString(w, `{"success":true,"result":{"id":"record"}}`)
	case target == "AmazonSSM.SendCommand":
		var input struct{ Parameters map[string][]string }
		_ = json.NewDecoder(r.Body).Decode(&input)
		f.shell = append(f.shell, input.Parameters["commands"]...)
		_, _ = io.WriteString(w, `{"Command":{"CommandId":"00000000-0000-0000-0000-000000000000"}}`)
	case target == "AmazonSSM.GetCommandInvocation":
		status := "Success"
		if f.failed {
			status = "Failed"
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"Status": status, "StandardOutputContent": f.output})
	case r.FormValue("Action") == "DescribeInstances":
		_, _ = fmt.Fprintf(w, `<DescribeInstancesResponse><reservationSet><item><instancesSet><item>
			<instanceId>i-123</instanceId><instanceState><name>%s</name></instanceState><ipAddress>2.2.2.2</ipAddress>
			</item></instancesSet></item></reservationSet></DescribeInstancesResponse>`, f.hostState)
	case r.FormValue("Action") == "StopInstances":
		f.stopped = true
		_, _ = io.WriteString(w, `<StopInstancesResponse></StopInstancesResponse>`)
	default:
		http.Error(w, "unexpected request", http.StatusNotImplemented)
	}
}

// RoundTrip answers the Discord requests and passes all other requests on.
func (f *fakeCloud) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host != "discord.com" {
		return (&http.Transport{}).RoundTrip(r)
	}

	f.requests = append(f.requests, r.URL.Path)
	recorder := httptest.NewRecorder()
	if strings.HasSuffix(r.URL.Path, "/roles") {
		_, _ = fmt.Fprintf(recorder, `[{"id":%q,"name":"mc-admin"},{"id":%q,"name":"member"}]`, adminRoleID, memberRoleID)
		return recorder.Result(), nil
	}

	var message struct{ Content string }
	_ = json.NewDecoder(r.Body).Decode(&message)
	f.messages = append(f.messages, message.Content)

	return recorder.Result(), nil
}

// runMC runs "/mc <subcommand>" as a member with the given role and returns the reply.
func (f *fakeCloud) runMC(t *testing.T, roleID, subcommand, rconCommand string) string {
	t.Helper()

	return f.run(t, "mc", roleID, subcommand, rconCommand)
}

// run runs "/<command> <subcommand>" as a member with the given role and returns the reply.
func (f *fakeCloud) run(t *testing.T, command, roleID, subcommand, rconCommand string) string {
	t.Helper()

	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	transport := http.DefaultTransport
	http.DefaultTransport = f
	t.Cleanup(func() { http.DefaultTransport = transport })

	for name, value := range map[string]string{
		"AWS_ENDPOINT_URL":      server.URL,
		"AWS_ACCESS_KEY_ID":     "test",
		"AWS_SECRET_ACCESS_KEY": "test",
		"CLOUDFLARE_BASE_URL":   server.URL,
		"CLOUDFLARE_API_TOKEN":  "token",
		"CLOUDFLARE_ZONE_ID":    "zone",
		"MC_ADDRESS":            "mc.example.com",
		"MC_CONTAINER_NAME":     "minecraft",
		"MC_INSTANCE_ID":        "i-123",
		"AWS_REGION":            "us-west-2",
		"PZ_ADDRESS":            "pz.example.com",
		"PZ_CONTAINER_NAME":     "projectzomboid",
		"PZ_INSTANCE_ID":        "i-456",
	} {
		t.Setenv(name, value)
	}

	option := map[string]any{"name": subcommand, "type": 1}
	if rconCommand != "" {
		option["options"] = []any{map[string]any{"name": "command", "type": 3, "value": rconCommand}}
	}
	raw, err := json.Marshal(map[string]any{
		"id": "1", "application_id": "2", "type": 2, "token": "interaction-token", "version": 1,
		"guild_id": "3", "channel_id": "4", "channel": map[string]any{"id": "4", "type": 0},
		"member": map[string]any{
			"user":  map[string]any{"id": "5", "username": "alice"},
			"roles": []string{roleID},
		},
		"data": map[string]any{"id": "6", "name": command, "type": 1, "options": []any{option}},
	})
	if err != nil {
		t.Fatal(err)
	}
	interaction, err := discord.UnmarshalInteraction(raw)
	if err != nil {
		t.Fatalf("unmarshal interaction: %v", err)
	}

	reply, err := Commands[command].Handler(interaction)
	if err != nil {
		t.Fatalf("/%s %s: %v", command, subcommand, err)
	}

	return reply
}

func TestMCStatusIsOpenToEveryone(t *testing.T) {
	tests := map[string]struct {
		cloud *fakeCloud
		want  []string
	}{
		"Host is stopped":   {&fakeCloud{hostState: "stopped"}, []string{"Server is Offline"}},
		"Host is starting":  {&fakeCloud{hostState: "pending"}, []string{"starting or stopping"}},
		"Server is loading": {&fakeCloud{hostState: "running", failed: true}, []string{"still loading"}},
		"nobody is online": {
			&fakeCloud{hostState: "running", output: "There are 0 of a max of 20 players online: "},
			[]string{"Online", "`mc.example.com`", "Players (0)"},
		},
		"players are online": {
			&fakeCloud{hostState: "running", output: "There are 2 of a max of 20 players online: Alice, _Bob_"},
			[]string{"Online", "`mc.example.com`", "Players (2): `Alice`, `_Bob_`"},
		},
		"player count is unknown": {
			&fakeCloud{hostState: "running", output: "a plugin changed this"},
			[]string{"Online", "`mc.example.com`", "Players: unknown"},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Setenv("MC_DISCORD_ADMIN_ROLE", "mc-admin")

			reply := test.cloud.runMC(t, memberRoleID, "status", "")

			for _, want := range test.want {
				if !strings.Contains(reply, want) {
					t.Errorf("reply %q does not contain %q", reply, want)
				}
			}
			if slices.ContainsFunc(test.cloud.requests, func(path string) bool { return strings.HasSuffix(path, "/roles") }) {
				t.Error("status must not depend on the guild roles")
			}
		})
	}
}

func TestMCStatusFitsDiscord(t *testing.T) {
	names := strings.Repeat("Sixteen_letters_, ", 299) + "Sixteen_letters_"
	cloud := &fakeCloud{hostState: "running", output: "There are 300 of a max of 300 players online: " + names}

	reply := cloud.runMC(t, memberRoleID, "status", "")

	if count := utf8.RuneCountInString(reply); count > 2000 {
		t.Errorf("reply has %d characters, but Discord allows 2000", count)
	}
	for _, want := range []string{"Players (300): `Sixteen_letters_`, ", "more"} {
		if !strings.Contains(reply, want) {
			t.Errorf("reply %q does not contain %q", reply, want)
		}
	}
}

func TestMCStartReply(t *testing.T) {
	failure := errors.New("failure")
	tests := map[string]struct {
		status  gameserver.Status
		err     error
		want    string
		wantErr error
	}{
		"Server is still loading": {
			status: gameserver.Status{State: gameserver.StateLoading},
			want:   "Server is still loading, run `/mc status`",
		},
		"Host went down": {err: gameserver.ErrHostStopped, want: "server stopped before"},
		"other error":    {err: failure, wantErr: failure},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			reply, err := formatStart("Minecraft", "mc", "mc.example.com", test.status, test.err)

			if !errors.Is(err, test.wantErr) {
				t.Errorf("got error %v, want %v", err, test.wantErr)
			}
			if !strings.Contains(reply, test.want) {
				t.Errorf("reply %q does not contain %q", reply, test.want)
			}
		})
	}
}

func TestMCAdminSubcommandsNeedTheRole(t *testing.T) {
	tests := map[string]struct{ adminRole, roleID string }{
		"member without the role": {"mc-admin", memberRoleID},
		"role is not configured":  {"", adminRoleID},
		"role does not exist":     {"other", adminRoleID},
	}
	for name, test := range tests {
		for _, subcommand := range []string{"start", "stop", "rcon"} {
			t.Run(name+"/"+subcommand, func(t *testing.T) {
				t.Setenv("MC_DISCORD_ADMIN_ROLE", test.adminRole)
				cloud := &fakeCloud{hostState: "running"}

				reply := cloud.runMC(t, test.roleID, subcommand, "list")

				if reply != "You do not have permission to run the command." {
					t.Errorf("unexpected reply %q", reply)
				}
				if len(cloud.shell) != 0 || cloud.stopped || len(cloud.messages) != 0 {
					t.Errorf("the handler acted without permission: %+v", cloud)
				}
			})
		}
	}
}

func TestMCStart(t *testing.T) {
	t.Setenv("MC_DISCORD_ADMIN_ROLE", "mc-admin")
	cloud := &fakeCloud{hostState: "running", output: "There are 0 of a max of 20 players online: "}

	reply := cloud.runMC(t, adminRoleID, "start", "")

	if !strings.Contains(reply, "Online") {
		t.Errorf("unexpected reply %q", reply)
	}
	if want := []string{"Starting the Minecraft server..."}; !slices.Equal(cloud.messages, want) {
		t.Errorf("got messages %q, want %q", cloud.messages, want)
	}
}

func TestMCStop(t *testing.T) {
	t.Setenv("MC_DISCORD_ADMIN_ROLE", "mc-admin")
	cloud := &fakeCloud{hostState: "running"}

	reply := cloud.runMC(t, adminRoleID, "stop", "")

	if !strings.Contains(reply, "Offline") {
		t.Errorf("unexpected reply %q", reply)
	}
	if want := []string{"Stopping the Minecraft server..."}; !slices.Equal(cloud.messages, want) {
		t.Errorf("got messages %q, want %q", cloud.messages, want)
	}
	if want := []string{"docker stop -t 120 'minecraft'"}; !slices.Equal(cloud.shell, want) {
		t.Errorf("got shell commands %q, want %q", cloud.shell, want)
	}
	if !cloud.stopped {
		t.Error("the Host was not stopped")
	}
}

func TestMCRCON(t *testing.T) {
	long := strings.Repeat("é`", 3000)
	tests := map[string]struct {
		cloud   *fakeCloud
		command string
		want    []string
	}{
		"shows the output": {
			&fakeCloud{hostState: "running", output: "Set the time to 1000\n"}, "time set 1000",
			[]string{"```\nSet the time to 1000\n```"},
		},
		"command without output": {
			&fakeCloud{hostState: "running"}, "save-all", []string{"Successfully sent the RCON command"},
		},
		"cuts long output": {
			&fakeCloud{hostState: "running", output: long}, "help", []string{"é", "```\n(output cut)"},
		},
		"output cannot close the code block": {
			&fakeCloud{hostState: "running", output: "a```b"}, "list", []string{"a", "b"},
		},
		"Host is stopped": {
			&fakeCloud{hostState: "stopped"}, "list", []string{"is not running"},
		},
		"command is a flag": {
			&fakeCloud{hostState: "running"}, "--help", []string{"must not start with `-`"},
		},
		"command fails": {
			&fakeCloud{hostState: "running", failed: true}, "list", []string{"did not run the command", "`/mc status`"},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Setenv("MC_DISCORD_ADMIN_ROLE", "mc-admin")

			reply := test.cloud.runMC(t, adminRoleID, "rcon", test.command)

			for _, want := range test.want {
				if !strings.Contains(reply, want) {
					t.Errorf("reply %q does not contain %q", reply, want)
				}
			}
			if count := utf8.RuneCountInString(reply); count > 2000 {
				t.Errorf("reply has %d characters, but Discord allows 2000", count)
			}
			if !utf8.ValidString(reply) {
				t.Error("the cut split a character")
			}
			if count := strings.Count(reply, "```"); count != 0 && count != 2 {
				t.Errorf("reply has %d code fences: %q", count, reply)
			}
		})
	}
}

func TestPZ(t *testing.T) {
	const players = "Players connected (2): \n-Alice\n-Bob\n"
	const playersCommand = "docker exec 'projectzomboid' rcon-cli -c /home/steam/server/rcon.yml 'players'"

	tests := map[string]struct {
		roleID, subcommand, rconCommand string
		output                          string
		shell                           []string
		want                            []string
	}{
		"status is open to everyone": {
			memberRoleID, "status", "", players, []string{playersCommand},
			[]string{"Project Zomboid Server is Online", "`pz.example.com`", "Players (2): `Alice`, `Bob`"},
		},
		"rcon": {
			adminRoleID, "rcon", `servermsg "it's late"`, "Message sent.",
			[]string{`docker exec 'projectzomboid' rcon-cli -c /home/steam/server/rcon.yml 'servermsg "it'\''s late"'`},
			[]string{"Message sent."},
		},
		"stop needs the role": {
			memberRoleID, "stop", "", "", nil, []string{"You do not have permission"},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Setenv("PZ_DISCORD_ADMIN_ROLE", "mc-admin")
			cloud := &fakeCloud{hostState: "running", output: test.output}

			reply := cloud.run(t, "pz", test.roleID, test.subcommand, test.rconCommand)

			for _, want := range test.want {
				if !strings.Contains(reply, want) {
					t.Errorf("reply %q does not contain %q", reply, want)
				}
			}
			if !slices.Equal(cloud.shell, test.shell) {
				t.Errorf("got shell commands %q, want %q", cloud.shell, test.shell)
			}
		})
	}
}
