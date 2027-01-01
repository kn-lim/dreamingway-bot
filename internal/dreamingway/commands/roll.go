package commands

import (
	"fmt"
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/kn-lim/chattingway/v3/gamble"
	"github.com/kn-lim/dreamingway-bot/internal/constants"
)

// roll handles /roll.
func roll(i discord.Interaction) (string, error) {
	output, value, err := gamble.Roll(i.(discord.ApplicationCommandInteraction).Data.(discord.SlashCommandInteractionData).String("dice"))
	if err != nil {
		return fmt.Sprintf(constants.InvalidRoll, strings.TrimPrefix(err.Error(), "gamble: ")), nil
	}

	return fmt.Sprintf("Rolled `%s` = **%d**", output, value), nil
}
