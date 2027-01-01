package dreamingway

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
	"github.com/kn-lim/dreamingway-bot/internal/utils"
)

// DeferredMessageResponse returns the response that tells Discord to expect the reply later.
func DeferredMessageResponse() discord.InteractionResponse {
	return discord.InteractionResponse{
		Type: discord.InteractionResponseTypeDeferredCreateMessage,
	}
}

// FetchGuildRoles returns all roles of a guild.
func FetchGuildRoles(guildID *snowflake.ID, token string) ([]discord.Role, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, fmt.Sprintf("%s/guilds/%s/roles", discordAPIBaseURL, guildID.String()), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bot %s", token))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		if utils.Logger != nil {
			utils.Logger.Errorw("failed to send http GET request",
				"error", err,
			)
		}

		return nil, err
	}
	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		var result map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			if utils.Logger != nil {
				utils.Logger.Errorw("failed to decode response body",
					"error", err,
				)
			}
		}
		if utils.Logger != nil {
			utils.Logger.Errorw("discord API error",
				"status", resp.Status,
				"error", result,
			)
		}
		return nil, fmt.Errorf("discord API error: %s: %v", resp.Status, result)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var roles []discord.Role
	if err := json.Unmarshal(body, &roles); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return roles, nil
}
