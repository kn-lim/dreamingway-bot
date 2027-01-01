package commands

import (
	"os"

	"github.com/disgoorg/disgo/discord"
	"github.com/kn-lim/chattingway/v3/gameserver"
	"github.com/kn-lim/chattingway/v3/minecraft"
)

// mc handles the subcommands of /mc.
func mc(i discord.Interaction) (string, error) {
	return gameServer(i, "Minecraft", os.Getenv("MC_DISCORD_ADMIN_ROLE"), gameserver.Server{
		Game:               minecraft.Game,
		InstanceID:         os.Getenv("MC_INSTANCE_ID"),
		Region:             os.Getenv("AWS_REGION"),
		Container:          os.Getenv("MC_CONTAINER_NAME"),
		Address:            os.Getenv("MC_ADDRESS"),
		CloudflareAPIToken: os.Getenv("CLOUDFLARE_API_TOKEN"),
		CloudflareZoneID:   os.Getenv("CLOUDFLARE_ZONE_ID"),
	})
}
