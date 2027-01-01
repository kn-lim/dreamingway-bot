package dreamingway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/kn-lim/dreamingway-bot/internal/utils"
)

// DreamingwayBot wraps the Discord bot client.
type DreamingwayBot struct {
	Client *bot.Client
}

// NewDreamingway returns a DreamingwayBot that uses the given bot token.
func NewDreamingway(token string) (*DreamingwayBot, error) {
	client, err := disgo.New(token)
	if err != nil {
		if utils.Logger != nil {
			utils.Logger.Errorw("failed to create discord client",
				"error", err,
			)
		}
		return nil, err
	}

	return &DreamingwayBot{
		Client: client,
	}, nil
}

// SendDeferredMessage sends a message in reply to the interaction with the given token.
// The first message replaces the deferred response, and later messages are follow-ups.
func SendDeferredMessage(appID, token, content string) error {
	payload, err := json.Marshal(map[string]string{
		"content": content,
	})
	if err != nil {
		if utils.Logger != nil {
			utils.Logger.Errorw("failed to marshal payload",
				"error", err,
			)
		}
		return err
	}

	url := fmt.Sprintf("%s/webhooks/%s/%s", discordAPIBaseURL, appID, token)

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, url, bytes.NewBuffer(payload))
	if err != nil {
		if utils.Logger != nil {
			utils.Logger.Errorw("failed to create http POST request",
				"error", err,
			)
		}
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bot %s", os.Getenv("DISCORD_BOT_TOKEN")))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		if utils.Logger != nil {
			utils.Logger.Errorw("failed to send http POST request",
				"error", err,
			)
		}

		return err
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
		return fmt.Errorf("discord API error: %s: %v", resp.Status, result)
	}

	return nil
}
