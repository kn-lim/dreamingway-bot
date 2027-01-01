package commands

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"

	"github.com/kn-lim/dreamingway-bot/internal/utils"
)

// SyncGlobalCommands deletes all global commands, then publishes the given commands.
func SyncGlobalCommands(client rest.Rest, applicationID snowflake.ID, commands map[string]Command) error {
	currentCmds, err := client.GetGlobalCommands(applicationID, false)
	if err != nil {
		return err
	}

	var deletedCmds []string
	for _, cmd := range currentCmds {
		if err := client.DeleteGlobalCommand(applicationID, cmd.ID()); err != nil {
			utils.Logger.Errorw("failed to delete global command",
				"command_id", cmd.ID(),
				"command_name", cmd.Name(),
			)
			return err
		}

		deletedCmds = append(deletedCmds, cmd.Name())
	}
	if utils.Logger != nil {
		utils.Logger.Infow("deleted global commands",
			"commands", deletedCmds,
		)
	}

	cmdSlice := make([]discord.ApplicationCommandCreate, 0, len(commands))
	for _, cmd := range commands {
		cmdSlice = append(cmdSlice, cmd.Command)
	}

	if _, err := client.SetGlobalCommands(applicationID, cmdSlice); err != nil {
		utils.Logger.Errorw("failed to set global commands",
			"commands", cmdSlice,
		)
		return err
	}
	var newCmds []string
	for _, cmd := range cmdSlice {
		newCmds = append(newCmds, cmd.CommandName())
	}
	if utils.Logger != nil {
		utils.Logger.Infow("synced global commands",
			"commands", newCmds,
		)
	}

	return nil
}

// SyncGuildCommands deletes all commands of a guild, then publishes the given commands.
func SyncGuildCommands(client rest.Rest, applicationID, guildID snowflake.ID, commands map[string]Command) error {
	currentCmds, err := client.GetGuildCommands(applicationID, guildID, false)
	if err != nil {
		return err
	}

	var deletedCmds []string
	for _, cmd := range currentCmds {
		if err := client.DeleteGuildCommand(applicationID, guildID, cmd.ID()); err != nil {
			utils.Logger.Errorw("failed to delete guild command",
				"command_id", cmd.ID(),
				"command_name", cmd.Name(),
			)
			return err
		}

		deletedCmds = append(deletedCmds, cmd.Name())
	}
	if utils.Logger != nil {
		utils.Logger.Infow("deleted guild commands",
			"guild_id", guildID,
			"commands", deletedCmds,
		)
	}

	cmdSlice := make([]discord.ApplicationCommandCreate, 0, len(commands))
	for _, cmd := range commands {
		cmdSlice = append(cmdSlice, cmd.Command)
	}

	if _, err := client.SetGuildCommands(applicationID, guildID, cmdSlice); err != nil {
		utils.Logger.Errorw("failed to set guild commands",
			"guild_id", guildID,
			"commands", cmdSlice,
		)
		return err
	}
	var newCmds []string
	for _, cmd := range cmdSlice {
		newCmds = append(newCmds, cmd.CommandName())
	}
	if utils.Logger != nil {
		utils.Logger.Infow("synced guild commands",
			"guild_id", guildID,
			"commands", newCmds,
		)
	}

	return nil
}
