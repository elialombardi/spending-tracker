package telegram

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/gofiber/fiber/v3"
)

type testAuth struct{ user.AuthService }

func (testAuth) ValidateToken(token string) (*user.User, error) {
	switch token {
	case "admin":
		return &user.User{ID: 1, Role: user.AdminRole}, nil
	case "writer":
		return &user.User{ID: 2, Role: user.WriterRole}, nil
	default:
		return nil, errors.New("invalid test token")
	}
}

func TestTelegramTestRoutes(t *testing.T) {
	auth := user.NewAuthMiddleware(testAuth{})
	request := func(app *fiber.App, method, path, token string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/telegram/"+path, strings.NewReader(`{"chat_id":"ignored","text":"ignored"}`))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.StatusCode, want, data)
		}
		return string(data)
	}

	unconfigured := fiber.New()
	RegisterRoutes(unconfigured, auth, nil)
	if got := request(unconfigured, http.MethodGet, "configuration", "admin", http.StatusOK); got != `{"configured":false}` {
		t.Fatalf("unexpected configuration: %s", got)
	}
	request(unconfigured, http.MethodPost, "test", "admin", http.StatusServiceUnavailable)

	for _, providerErr := range []error{nil, errors.New("simulated upstream error")} {
		app := fiber.New()
		sent := make(chan string, 3)
		registerRoutes(app, auth, func(_ context.Context, message string) error {
			sent <- message
			return providerErr
		})
		request(app, http.MethodPost, "test", "", http.StatusUnauthorized)
		request(app, http.MethodPost, "test", "writer", http.StatusForbidden)
		request(app, http.MethodGet, "configuration", "writer", http.StatusForbidden)
		if got := request(app, http.MethodGet, "configuration", "admin", http.StatusOK); got != `{"configured":true}` || len(sent) != 0 {
			t.Fatalf("unexpected configuration or unauthorized send: %s", got)
		}
		if providerErr == nil {
			request(app, http.MethodPost, "test", "admin", http.StatusNoContent)
		} else if got := request(app, http.MethodPost, "test", "admin", http.StatusBadGateway); strings.Contains(got, providerErr.Error()) {
			t.Fatalf("exposed upstream error: %s", got)
		}
		if len(sent) != 1 || <-sent != testMessage {
			t.Fatal("expected exactly one fixed test message")
		}
	}
}
