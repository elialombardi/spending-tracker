package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

type Client struct {
	token  string
	chatID string
	http   *http.Client
	appURL string
}

// New returns nil when Telegram is not configured.
func New(token, chatID string) (*Client, error) {
	if token == "" && chatID == "" {
		return nil, nil
	}
	if !regexp.MustCompile(`^[0-9]+:[A-Za-z0-9_-]+$`).MatchString(token) || strings.TrimSpace(chatID) == "" {
		return nil, errors.New("TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID must both be configured with a valid bot token and nonempty chat ID")
	}
	appURL := strings.TrimRight(os.Getenv("TELEGRAM_APP_URL"), "/")
	if appURL != "" {
		u, err := url.Parse(appURL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return nil, errors.New("TELEGRAM_APP_URL must be an HTTPS application URL")
		}
	}
	return &Client{
		appURL: appURL,
		token:  token, chatID: strings.TrimSpace(chatID),
		http: &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
	}, nil
}

func (c *Client) Send(ctx context.Context, text string) error {
	return c.SendTo(ctx, c.chatID, text)
}

func (c *Client) SendTo(ctx context.Context, chatID, text string) error {
	return c.sendMessage(ctx, chatID, text, nil)
}

type button struct {
	Text string `json:"text"`
	URL  string `json:"url"`
}

func (c *Client) SendBriefing(ctx context.Context, chatID, text string, admin bool) error {
	if c.appURL == "" {
		return c.SendTo(ctx, chatID, text)
	}
	rows := [][]button{
		{{"Calendar", c.appURL + "/calendar"}, {"To-dos & shopping", c.appURL + "/notes"}},
		{{"Workouts", c.appURL + "/workout"}},
	}
	if admin {
		rows[1] = append(rows[1], button{"Budget", c.appURL + "/dashboard"})
	}
	return c.sendMessage(ctx, chatID, text, rows)
}

func (c *Client) sendMessage(ctx context.Context, chatID, text string, rows [][]button) error {
	var result struct {
		OK bool `json:"ok"`
	}
	payload := map[string]any{"chat_id": chatID, "text": text}
	if len(rows) > 0 {
		payload["reply_markup"] = map[string]any{"inline_keyboard": rows}
	}
	err := c.request(ctx, "sendMessage", payload, &result)
	if err != nil {
		return err
	}
	if !result.OK {
		return errors.New("Telegram rejected the message")
	}
	return nil
}

func (c *Client) request(ctx context.Context, method string, payload, result any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode Telegram request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.telegram.org/bot"+c.token+"/"+method, bytes.NewReader(body))
	if err != nil {
		return errors.New("create Telegram request")
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// Transport errors contain the request URL, which includes the bot token.
		return errors.New("Telegram request failed (transport error or timeout)")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Telegram returned HTTP %d", response.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(result); err != nil {
		return errors.New("invalid Telegram response")
	}
	return nil
}
