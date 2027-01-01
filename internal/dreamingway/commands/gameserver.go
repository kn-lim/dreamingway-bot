package commands

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/kn-lim/chattingway/v3/aws"
	"github.com/kn-lim/chattingway/v3/gameserver"
	"github.com/kn-lim/dreamingway-bot/internal/constants"
	"github.com/kn-lim/dreamingway-bot/internal/dreamingway"
	"github.com/kn-lim/dreamingway-bot/internal/utils"
)

// The time limit of each subcommand.
// All must fit the timeout of the task Lambda function, which is 300 seconds by default.
const (
	rconTimeout   = time.Minute
	startTimeout  = 4 * time.Minute
	statusTimeout = 30 * time.Second
	stopTimeout   = 4 * time.Minute
)

// gameServer handles the subcommands of every game server command.
// name is the name of the game, and adminRole is the name of the Discord role that can run all subcommands.
func gameServer(i discord.Interaction, name, adminRole string, server gameserver.Server) (string, error) {
	subCommand := i.(discord.ApplicationCommandInteraction).SlashCommandInteractionData()
	command := subCommand.CommandName()

	// Everyone can see the status
	if *subCommand.SubCommandName != "status" {
		isAdmin, err := hasRole(i, adminRole)
		if err != nil {
			return "", err
		}
		if !isAdmin {
			return constants.Unauthorized, nil
		}
	}

	switch *subCommand.SubCommandName {
	case "rcon": // /<command> rcon <command>
		ctx, cancel := context.WithTimeout(context.TODO(), rconTimeout)
		defer cancel()

		output, err := server.RCON(ctx, subCommand.String("command"))
		if errors.Is(err, gameserver.ErrHostNotRunning) {
			return fmt.Sprintf(constants.GameHostNotRunning, name, command), nil
		}
		if errors.Is(err, gameserver.ErrInvalidCommand) {
			return constants.GameInvalidCommand, nil
		}
		if errors.Is(err, aws.ErrCommandFailed) {
			if utils.Logger != nil {
				utils.Logger.Errorw("failed to run RCON command",
					"command", command,
					"error", err,
				)
			}
			return fmt.Sprintf(constants.GameRCONFailed, name, command), nil
		}
		if err != nil {
			return "", err
		}

		return formatOutput(output), nil
	case "start": // /<command> start
		if err := dreamingway.SendDeferredMessage(i.ApplicationID().String(), i.Token(), fmt.Sprintf(constants.GameServerStart, name)); err != nil {
			return "", err
		}

		ctx, cancel := context.WithTimeout(context.TODO(), startTimeout)
		defer cancel()

		status, err := server.Start(ctx)
		logCause(command, status)

		return formatStart(name, command, server.Address, status, err)
	case "status": // /<command> status
		ctx, cancel := context.WithTimeout(context.TODO(), statusTimeout)
		defer cancel()

		status, err := server.Status(ctx)
		if err != nil {
			return "", err
		}
		logCause(command, status)

		return formatStatus(name, server.Address, status), nil
	case "stop": // /<command> stop
		if err := dreamingway.SendDeferredMessage(i.ApplicationID().String(), i.Token(), fmt.Sprintf(constants.GameServerStop, name)); err != nil {
			return "", err
		}

		ctx, cancel := context.WithTimeout(context.TODO(), stopTimeout)
		defer cancel()

		if err := server.Stop(ctx); err != nil {
			return "", err
		}

		return fmt.Sprintf(constants.GameStatusOffline, name), nil
	}

	return "", fmt.Errorf("invalid %s subcommand", command)
}

// logCause logs the reason that a server does not answer, because the reply leaves it out.
func logCause(command string, status gameserver.Status) {
	if status.Cause != nil && utils.Logger != nil {
		utils.Logger.Errorw("server does not answer",
			"command", command,
			"error", status.Cause,
		)
	}
}

// formatStart builds the reply for the result of a start.
func formatStart(name, command, address string, status gameserver.Status, err error) (string, error) {
	if errors.Is(err, gameserver.ErrHostStopped) {
		return fmt.Sprintf(constants.GameStartHostStopped, name, command), nil
	}
	if err != nil {
		return "", err
	}

	if status.State == gameserver.StateLoading {
		return fmt.Sprintf(constants.GameStartLoading, command), nil
	}

	return formatStatus(name, address, status), nil
}

// formatStatus builds the reply for a status.
func formatStatus(name, address string, status gameserver.Status) string {
	switch status.State {
	case gameserver.StateHostStopped:
		return fmt.Sprintf(constants.GameStatusOffline, name)
	case gameserver.StateHostChanging:
		return fmt.Sprintf(constants.GameStatusChanging, name)
	case gameserver.StateLoading:
		return fmt.Sprintf(constants.GameStatusLoading, name)
	}

	online := fmt.Sprintf(constants.GameStatusOnline+"\nAddress: `%s`\n", name, address)
	if status.PlayerCount == nil {
		return online + "Players: unknown"
	}

	return online + fmt.Sprintf("Players (%d)", *status.PlayerCount) + formatPlayers(status.Players)
}

// formatPlayers builds the list of player names.
// If the list is too long for Discord, it ends with the number of names left out.
func formatPlayers(players []string) string {
	var b strings.Builder

	for index, name := range players {
		separator := ", "
		if index == 0 {
			separator = ": "
		}

		item := fmt.Sprintf("%s`%s`", separator, name)
		if b.Len()+len(item) > constants.MaxReplyText {
			fmt.Fprintf(&b, " and %d more", len(players)-index)
			break
		}

		b.WriteString(item)
	}

	return b.String()
}

// formatOutput builds the reply for the output of an RCON command, and cuts output that is too long for Discord.
func formatOutput(output string) string {
	if output == "" {
		return "Successfully sent the RCON command"
	}

	// A zero-width space after each backtick keeps the output from closing the code block
	output = strings.ReplaceAll(output, "`", "`\u200b")

	note := ""
	if len(output) > constants.MaxReplyText {
		// ToValidUTF8 removes a character that the cut split
		output = strings.ToValidUTF8(output[:constants.MaxReplyText], "")
		note = "\n(output cut)"
	}

	return "Successfully sent the RCON command and received the output:\n```\n" + output + "\n```" + note
}
