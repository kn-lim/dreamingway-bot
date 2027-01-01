//nolint:unused // TODO: Remove when counter commands are being used
package commands

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/kn-lim/chattingway/v3/counter"
)

// counterCooldown is the time between two increments of one counter in one guild.
const counterCooldown = 1 * time.Minute

// countPlaceholder is the text in a counter message that the count replaces.
const countPlaceholder = "{count}"

// newCounter returns a command that increments the counter with the same name.
func newCounter(name, description string) Command {
	return Command{
		Command: discord.SlashCommandCreate{
			Name:        name,
			Description: description,
		},
		Handler: incrementCounter,
	}
}

// incrementCounter adds one to the counter named after the command.
func incrementCounter(i discord.Interaction) (string, error) {
	guildID := i.GuildID()
	if guildID == nil {
		return "", ErrServerOnly
	}

	name := i.(discord.ApplicationCommandInteraction).Data.CommandName()

	c, err := counter.Increment(
		context.TODO(),
		os.Getenv("COUNTER_TABLE_NAME"),
		os.Getenv("AWS_REGION"),
		guildID.String(),
		name,
		counterCooldown,
	)
	if err != nil {
		var cooldown *counter.CooldownError
		if errors.As(err, &cooldown) {
			return fmt.Sprintf("`/%s` is on cooldown. Try again in %s.",
				name, cooldown.Remaining.Round(time.Second)), nil
		}

		return "", err
	}

	return renderCounter(c), nil
}

// renderCounter builds the reply for a counter from its message.
// A message without the placeholder gets the count at the end.
// A counter without a message shows its name and the count.
func renderCounter(c counter.Counter) string {
	if c.Message == "" {
		return fmt.Sprintf("%s: %d", c.Name, c.Count)
	}

	count := strconv.FormatInt(c.Count, 10)
	if strings.Contains(c.Message, countPlaceholder) {
		return strings.ReplaceAll(c.Message, countPlaceholder, count)
	}

	return fmt.Sprintf("%s (%s)", c.Message, count)
}
