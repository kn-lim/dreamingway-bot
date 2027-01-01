package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/disgoorg/disgo/discord"

	"github.com/kn-lim/dreamingway-bot/internal/constants"
	"github.com/kn-lim/dreamingway-bot/internal/dreamingway"
	"github.com/kn-lim/dreamingway-bot/internal/dreamingway/commands"
	"github.com/kn-lim/dreamingway-bot/internal/utils"
)

func handler(ctx context.Context, rawInteraction json.RawMessage) error {
	var err error
	utils.Logger, err = utils.NewLogger(true)
	if err != nil {
		log.Printf("couldn't initialize logger: %v", err)
		return err
	}

	interaction, err := discord.UnmarshalInteraction(rawInteraction)
	if err != nil {
		utils.Logger.Errorw("couldn't unmarshal interaction",
			"error", err,
			"interaction", string(rawInteraction),
		)
		return err
	}

	cmds := commands.Commands
	cmd, ok := cmds[interaction.(discord.ApplicationCommandInteraction).Data.CommandName()]
	if !ok {
		utils.Logger.Errorw("command does not exist",
			"command", interaction.(discord.ApplicationCommandInteraction).Data.CommandName(),
			"sub_command", interaction.(discord.ApplicationCommandInteraction).SlashCommandInteractionData().SubCommandName,
			"username", interaction.User().Username,
			"guild_id", interaction.GuildID(),
		)
		return dreamingway.SendDeferredMessage(
			interaction.ApplicationID().String(),
			interaction.Token(),
			fmt.Sprintf(constants.CommandNotFound, interaction.(discord.ApplicationCommandInteraction).Data.CommandName()),
		)
	}

	var msg string
	if cmd.Handler != nil {
		utils.Logger.Infow("running command handler",
			"command", interaction.(discord.ApplicationCommandInteraction).Data.CommandName(),
			"sub_command", interaction.(discord.ApplicationCommandInteraction).SlashCommandInteractionData().SubCommandName,
			"username", interaction.User().Username,
			"guild_id", interaction.GuildID(),
		)

		msg, err = cmd.Handler(interaction)
		if err != nil {
			utils.Logger.Errorw("error running command handler",
				"command", interaction.(discord.ApplicationCommandInteraction).Data.CommandName(),
				"sub_command", interaction.(discord.ApplicationCommandInteraction).SlashCommandInteractionData().SubCommandName,
				"username", interaction.User().Username,
				"guild_id", interaction.GuildID(),
				"error", err,
			)
			return dreamingway.SendDeferredMessage(
				interaction.ApplicationID().String(),
				interaction.Token(),
				errorReply(interaction.(discord.ApplicationCommandInteraction).Data.CommandName(), err),
			)
		}
	}

	if msg == "" {
		utils.Logger.Errorw("got empty message",
			"command", interaction.(discord.ApplicationCommandInteraction).Data.CommandName(),
			"sub_command", interaction.(discord.ApplicationCommandInteraction).SlashCommandInteractionData().SubCommandName,
			"username", interaction.User().Username,
			"guild_id", interaction.GuildID(),
		)
		return dreamingway.SendDeferredMessage(
			interaction.ApplicationID().String(),
			interaction.Token(),
			fmt.Sprintf(constants.CommandNoReply, interaction.(discord.ApplicationCommandInteraction).Data.CommandName()),
		)
	}

	return dreamingway.SendDeferredMessage(
		interaction.ApplicationID().String(),
		interaction.Token(),
		msg,
	)
}

// errorReply builds the reply for a failed command.
// It leaves out the error, which can hold details of the AWS account.
func errorReply(command string, err error) string {
	if errors.Is(err, commands.ErrServerOnly) {
		return constants.ServerOnly
	}

	return fmt.Sprintf(constants.CommandFailed, command)
}

func main() {
	lambda.Start(handler)
}
