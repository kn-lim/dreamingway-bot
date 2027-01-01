package commands

import (
	"errors"
	"os"
	"slices"

	"github.com/disgoorg/disgo/discord"
	"github.com/kn-lim/dreamingway-bot/internal/dreamingway"
)

// ErrServerOnly is returned when a command that needs a Discord server is used in a direct message.
var ErrServerOnly = errors.New("command must be sent from a server")

// hasRole reports whether the member holds the role named roleName.
func hasRole(i discord.Interaction, roleName string) (bool, error) {
	member := i.Member()
	if member == nil {
		return false, ErrServerOnly
	}

	roles, err := dreamingway.FetchGuildRoles(i.GuildID(), os.Getenv("DISCORD_BOT_TOKEN"))
	if err != nil {
		return false, err
	}

	for _, role := range roles {
		if role.Name == roleName {
			return slices.Contains(member.RoleIDs, role.ID), nil
		}
	}

	return false, nil
}
