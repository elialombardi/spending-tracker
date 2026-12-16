package telegram

import (
	"context"
	"errors"
	"log"
	"strconv"
	"strings"
	"time"
)

func (c *Client) StartListener(ctx context.Context, createNote noteCreator, link func(context.Context, string, string) error) (<-chan struct{}, error) {
	if c == nil {
		return nil, errors.New("Telegram listener requires TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID")
	}
	chatID, err := strconv.ParseInt(c.chatID, 10, 64)
	if err != nil || chatID == 0 {
		return nil, errors.New("Telegram listener requires a numeric TELEGRAM_CHAT_ID")
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		var offset int64
		for ctx.Err() == nil {
			var updates struct {
				OK     bool `json:"ok"`
				Result []struct {
					ID      int64 `json:"update_id"`
					Message struct {
						Text string `json:"text"`
						Chat struct {
							ID   int64  `json:"id"`
							Type string `json:"type"`
						} `json:"chat"`
					} `json:"message"`
				} `json:"result"`
			}
			err := c.request(ctx, "getUpdates", map[string]any{
				"offset": offset, "timeout": 5, "limit": 10, "allowed_updates": []string{"message"},
			}, &updates)
			if err == nil && (!updates.OK || updates.Result == nil) {
				err = errors.New("Telegram did not return an update list")
			}
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Printf("Telegram listener: %v", err)
				select {
				case <-ctx.Done():
					return
				case <-time.After(5 * time.Second):
					continue
				}
			}
			for _, update := range updates.Result {
				offset = update.ID + 1
				text := strings.TrimSpace(update.Message.Text)
				command, args, _ := strings.Cut(text, " ")
				chat := update.Message.Chat
				if command == "/calendar" && chat.Type == "private" && chat.ID > 0 {
					id := strconv.FormatInt(chat.ID, 10)
					reply := "Calendar linked. You can now set personal reminders."
					if err := link(ctx, args, id); err != nil {
						log.Printf("Telegram calendar link: %v", err)
						reply = "Unable to link. Check that this chat is not already linked and request a fresh code."
					}
					if err := c.SendTo(ctx, id, reply); err != nil {
						log.Printf("Telegram calendar reply: %v", err)
					}
					continue
				}
				if chat.ID != chatID {
					continue
				}
				switch {
				case text == "/update_dns" || text == "update_dns":
					if err := c.handleUpdateDNS(ctx); err != nil {
						log.Printf("Telegram update_dns: %v", err)
					}
				case command == "/add_note" || command == "add_note":
					if err := c.handleAddNote(ctx, args, createNote); err != nil {
						log.Printf("Telegram add_note: %v", err)
					}
				}
			}
		}
	}()
	return done, nil
}

func (c *Client) handleUpdateDNS(ctx context.Context) error {
	summary, err := updateDNS(ctx, c.http)
	if err != nil {
		summary = strings.TrimSpace(summary + " Error: " + err.Error())
	}
	return errors.Join(err, c.Send(ctx, "update_dns: "+summary))
}
