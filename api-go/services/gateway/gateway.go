package gateway

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/valyala/fasthttp"
	"github.com/valyala/fasthttp/fasthttpadaptor"
)

type upstreamService string

const (
	identity     upstreamService = "identity"
	finance      upstreamService = "finance"
	productivity upstreamService = "productivity"
	integrations upstreamService = "integrations"
)

func RegisterPublic(app *fiber.App) {
	app.Use(cors.New())
	app.Get("/api/version", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"version": os.Getenv("APP_VERSION")})
	})
}

func RegisterProxy(app *fiber.App) error {
	upstreams := make(map[upstreamService]fasthttp.RequestHandler)
	for _, role := range []upstreamService{identity, finance, productivity, integrations} {
		key := strings.ToUpper(string(role)) + "_URL"
		target, err := url.Parse(os.Getenv(key))
		if err != nil || target.Hostname() == "" || target.User != nil ||
			(target.Scheme != "http" && target.Scheme != "https") ||
			(target.Path != "" && target.Path != "/") || target.ForceQuery || target.RawQuery != "" || target.Fragment != "" {
			return fmt.Errorf("%s must be an HTTP(S) origin", key)
		}
		target.Path = ""
		proxy := &httputil.ReverseProxy{
			Rewrite: func(request *httputil.ProxyRequest) {
				request.SetURL(target)
				request.SetXForwarded()
			},
			ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
				log.Printf("%s upstream unavailable: %v", role, err)
				http.Error(w, "Bad Gateway", http.StatusBadGateway)
			},
		}
		upstreams[role] = fasthttpadaptor.NewFastHTTPHandler(proxy)
	}
	app.All("/api/*", func(c fiber.Ctx) error {
		if forward := upstreams[apiOwner(c.Path())]; forward != nil {
			// Preserve the original request target, including escaped characters in route parameters.
			forward(c.RequestCtx())
			return nil
		}
		return fiber.ErrNotFound
	})
	return nil
}

func apiOwner(path string) upstreamService {
	domain, rest, _ := strings.Cut(strings.TrimPrefix(strings.ToLower(path), "/api/"), "/")
	switch domain {
	case "auth", "users":
		return identity
	case "v1":
		group, _, _ := strings.Cut(rest, "/")
		if group == "auth" {
			return identity
		}
	case "transactions", "categories", "reports", "fuel":
		return finance
	case "projects", "tasks", "locations", "tags", "geoapify", "sessions", "workouts", "note-folders", "notes", "diary", "calendar":
		return productivity
	case "boxing-events", "youtube", "marketplace-searches", "fantacalcio", "telegram", "calendar-telegram":
		return integrations
	}
	return ""
}
