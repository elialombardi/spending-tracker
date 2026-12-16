package gateway

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	financeService "github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/finance"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/biometric"
	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	integrationsService "github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/integrations"
	productivityService "github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity"
	"github.com/gofiber/fiber/v3"
)

func TestGatewayForwardsDomainRequests(t *testing.T) {
	for _, role := range []upstreamService{identity, finance, productivity, integrations} {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			payload, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
			}
			if r.Header.Get("Authorization") != "Bearer test-token" {
				t.Error("authorization header was not forwarded")
			}
			if strings.Contains(r.Header.Get("X-Forwarded-For"), "192.0.2.99") {
				t.Error("untrusted forwarding header reached backend")
			}
			w.Header().Set("Location", "/api/result")
			w.WriteHeader(http.StatusAccepted)
			fmt.Fprintf(w, "%s %s %s %s", role, r.Method, r.RequestURI, payload)
		}))
		t.Cleanup(upstream.Close)
		t.Setenv(strings.ToUpper(string(role))+"_URL", upstream.URL)
	}

	app := fiber.New()
	RegisterPublic(app)
	if err := RegisterProxy(app); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method, target string
		role           upstreamService
	}{
		{http.MethodPost, "/api/auth/login", identity},
		{http.MethodPost, "/api/auth/mfa/confirm", identity},
		{http.MethodPost, "/api/v1/auth/challenge", identity},
		{http.MethodPost, "/api/transactions/imports/poste-italiane?dryRun=true", finance},
		{http.MethodPatch, "/api/tags/a%2Fb?include=x%2By", productivity},
		{http.MethodGet, "/api/youtube/oauth/callback?code=a%2Bb", integrations},
		{http.MethodPost, "/api/fantacalcio/42/actions", integrations},
		{http.MethodPost, "/api/telegram/test", integrations},
		{http.MethodGet, "/api/calendar-telegram/link", integrations},
		{http.MethodPut, "/api/calendar/events/1", productivity},
		{http.MethodGet, "/api/reports-unknown", ""},
		{http.MethodGet, "/api/v1/auth-other", ""},
	} {
		t.Run(tc.target, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.target, strings.NewReader("payload"))
			req.Header.Set("Authorization", "Bearer test-token")
			req.Header.Set("X-Forwarded-For", "192.0.2.99")
			req.Header.Set("Origin", "https://client.example")
			res, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if tc.role == "" {
				if res.StatusCode != http.StatusNotFound {
					t.Fatalf("status = %d, want 404", res.StatusCode)
				}
				return
			}
			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			want := fmt.Sprintf("%s %s %s payload", tc.role, tc.method, tc.target)
			if res.StatusCode != http.StatusAccepted || string(body) != want {
				t.Fatalf("status = %d, body = %q; want 202, %q", res.StatusCode, body, want)
			}
			if res.Header.Get("Location") != "/api/result" || res.Header.Get("Access-Control-Allow-Origin") != "*" {
				t.Fatalf("missing response headers: %v", res.Header)
			}
		})
	}
}

func TestGatewayCoversServiceRoutes(t *testing.T) {
	for _, key := range []string{"BOXING_SYNC_ENABLED", "YOUTUBE_SYNC_ENABLED", "SEARCH_SYNC_ENABLED"} {
		t.Setenv(key, "false")
	}
	for _, key := range []string{"EBAY_CLIENT_ID", "EBAY_CLIENT_SECRET", "TELEGRAM_BOT_TOKEN", "TELEGRAM_CHAT_ID", "FANTACALCIO_API_FOOTBALL_KEY"} {
		t.Setenv(key, "")
	}
	middleware := user.NewAuthMiddleware(nil)
	for _, role := range []upstreamService{identity, finance, productivity, integrations} {
		app := fiber.New()
		switch role {
		case identity:
			user.NewUserHandler(nil, nil).SetupRoutes(app, middleware)
			biometric.NewHandler(nil, nil).RegisterRoutes(app, middleware.Authenticate)
		case finance:
			financeService.Register(app, nil, middleware)
		case productivity:
			productivityService.Register(app, nil, middleware)
		case integrations:
			closeIntegrations, err := integrationsService.Register(app, nil, middleware, context.Background())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := closeIntegrations(); err != nil {
					t.Error(err)
				}
			})
		}
		for _, route := range app.GetRoutes(true) {
			if got := apiOwner(route.Path); got != role {
				t.Errorf("%s %s routed to %q, want %q", route.Method, route.Path, got, role)
			}
		}
	}
}
