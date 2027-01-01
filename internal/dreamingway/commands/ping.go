package commands

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/kn-lim/chattingway/v3/healthcheck"
)

// ping handles /ping.
func ping(i discord.Interaction) (string, error) {
	return healthcheck.Ping(), nil
}
