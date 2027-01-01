package commands

import (
	"fmt"

	"github.com/disgoorg/disgo/discord"
	"github.com/kn-lim/chattingway/v3/gamble"
)

// coinflip handles /coinflip.
func coinflip(i discord.Interaction) (string, error) {
	return fmt.Sprintf("Flipped `%s`", gamble.CoinFlip()), nil
}
