package commands

import (
	"os"

	"github.com/disgoorg/disgo/discord"
	"github.com/kn-lim/chattingway/v3/gameserver"
	"github.com/kn-lim/chattingway/v3/projectzomboid"
)

// pz handles the subcommands of /pz.
func pz(i discord.Interaction) (string, error) {
	return gameServer(i, "Project Zomboid", os.Getenv("PZ_DISCORD_ADMIN_ROLE"), gameserver.Server{
		Game:               projectzomboid.Game,
		InstanceID:         os.Getenv("PZ_INSTANCE_ID"),
		Region:             os.Getenv("AWS_REGION"),
		Container:          os.Getenv("PZ_CONTAINER_NAME"),
		Address:            os.Getenv("PZ_ADDRESS"),
		CloudflareAPIToken: os.Getenv("CLOUDFLARE_API_TOKEN"),
		CloudflareZoneID:   os.Getenv("CLOUDFLARE_ZONE_ID"),
	})
}
