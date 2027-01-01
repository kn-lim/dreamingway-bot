package commands

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/disgoorg/disgo/discord"
)

func TestRollReply(t *testing.T) {
	tests := map[string]struct{ dice, want string }{
		"valid roll":   {"1d1+2", "Rolled `"},
		"invalid roll": {"banana", "Invalid roll: use a format like `2d6+3`."},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			payload := fmt.Sprintf(`{"type": 2, "data": {"type": 1, "name": "roll",
				"options": [{"type": 3, "name": "dice", "value": %q}]}}`, test.dice)
			var interaction discord.ApplicationCommandInteraction
			if err := json.Unmarshal([]byte(payload), &interaction); err != nil {
				t.Fatal(err)
			}

			reply, err := roll(interaction)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(reply, test.want) {
				t.Errorf("reply = %q, want it to start with %q", reply, test.want)
			}
		})
	}
}
