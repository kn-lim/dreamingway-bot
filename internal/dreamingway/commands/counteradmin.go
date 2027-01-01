package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/kn-lim/chattingway/v3/counter"
	"github.com/kn-lim/dreamingway-bot/internal/constants"
)

// counterAdmin handles the subcommands of /counter.
func counterAdmin(i discord.Interaction) (string, error) {
	guildID := i.GuildID()
	if guildID == nil {
		return "", ErrServerOnly
	}

	data := i.(discord.ApplicationCommandInteraction).SlashCommandInteractionData()
	if data.SubCommandName == nil {
		return "", errors.New("missing counter subcommand")
	}

	table := os.Getenv("COUNTER_TABLE_NAME")
	region := os.Getenv("AWS_REGION")

	// list only reads, so it needs no role
	if *data.SubCommandName != "list" {
		allowed, err := hasRole(i, os.Getenv("COUNTER_DISCORD_ADMIN_ROLE"))
		if err != nil {
			return "", err
		}
		if !allowed {
			return constants.Unauthorized, nil
		}
	}

	switch *data.SubCommandName {
	case "set": // /counter set <name> <value>
		c, err := counter.Set(context.TODO(), table, region, guildID.String(),
			data.String("name"), int64(data.Int("value")))
		if err != nil {
			return "", err
		}

		return fmt.Sprintf("Set `%s` to `%d`.", c.Name, c.Count), nil
	case "message": // /counter message <name> <message>
		c, err := counter.SetMessage(context.TODO(), table, region, guildID.String(),
			data.String("name"), data.String("message"))
		if err != nil {
			return "", err
		}

		return fmt.Sprintf("Set the message for `%s`. It now replies: %s",
			c.Name, renderCounter(c)), nil
	case "list": // /counter list
		counters, err := counter.List(context.TODO(), table, region, guildID.String())
		if err != nil {
			return "", err
		}

		return formatCounterList(counters), nil
	}

	return "", errors.New("invalid counter subcommand")
}

// formatCounterList builds the reply for the list subcommand.
// If the list is too long for Discord, formatCounterList stops and reports the rest.
func formatCounterList(counters []counter.Counter) string {
	if len(counters) == 0 {
		return "This server has no counters yet."
	}

	var b strings.Builder
	b.WriteString("**Counters**\n")

	for index, c := range counters {
		line := fmt.Sprintf("- `%s`: %d\n", c.Name, c.Count)
		if b.Len()+len(line) > constants.MaxReplyText {
			fmt.Fprintf(&b, "...and %d more.", len(counters)-index)
			break
		}

		b.WriteString(line)
	}

	return b.String()
}
