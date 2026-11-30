package user

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

func TestAdministratorManagesAccountAndRevokesSessions(t *testing.T) {
	conn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetMaxOpenConns(1)
	db, err := gorm.Open(sqlite.New(sqlite.Config{Conn: conn}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&User{}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SPENDING_TRACKER_ADMIN_USERNAME", "bootstrap-admin")
	t.Setenv("SPENDING_TRACKER_ADMIN_PASSWORD", "test-admin-pass")
	t.Setenv("SPENDING_TRACKER_WRITER_USERNAME", "bootstrap-writer")
	t.Setenv("SPENDING_TRACKER_WRITER_PASSWORD", "test-writer-pass")
	users := NewUserService(db)
	if err := users.SeedDefaultUsers(); err != nil {
		t.Fatal(err)
	}
	auth := NewAuthService(users)
	app := fiber.New()
	NewUserHandler(users, auth).SetupRoutes(app, NewAuthMiddleware(auth))
	request := func(method, path, token, body string, status int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, "/api"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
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
		if res.StatusCode != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.StatusCode, status, data)
		}
		return data
	}
	signIn := func(name, password string, status int) string {
		t.Helper()
		body, err := json.Marshal(LoginRequest{Username: name, Password: password})
		if err != nil {
			t.Fatal(err)
		}
		data := request(http.MethodPost, "/auth/login", "", string(body), status)
		if status != http.StatusOK {
			return ""
		}
		var response AuthTokenResponse
		if err := json.Unmarshal(data, &response); err != nil || response.AccessToken == "" {
			t.Fatalf("invalid sign-in response: %s (%v)", data, err)
		}
		return response.AccessToken
	}
	admin := signIn("bootstrap-admin", "test-admin-pass", 200)
	writer := signIn("bootstrap-writer", "test-writer-pass", 200)
	adminAccount, err := users.GetByUsername("bootstrap-admin")
	if err != nil {
		t.Fatal(err)
	}
	self := "/users/" + strconv.FormatUint(uint64(adminAccount.ID), 10)
	request(http.MethodGet, "/users", "", "", 401)
	request(http.MethodGet, "/users", writer, "", 403)
	request(http.MethodPut, self, writer, `{"role":"Reader"}`, 403)
	request(http.MethodPut, self, admin, `{"disabled":true}`, 403)
	request(http.MethodPut, self, admin, `{"role":"Writer"}`, 403)
	request(http.MethodDelete, self, admin, "", 403)

	data := request(http.MethodPost, "/users", admin, `{"username":"guest-admin","password":"old-password","role":"Admin"}`, 201)
	var created struct{ Data UserResponse }
	if err := json.Unmarshal(data, &created); err != nil || created.Data.ID == 0 || created.Data.Disabled {
		t.Fatalf("invalid creation response: %s (%v)", data, err)
	}
	path := "/users/" + strconv.FormatUint(uint64(created.Data.ID), 10)
	token := signIn("guest-admin", "old-password", 200)
	request(http.MethodGet, path, token, "", 200)
	request(http.MethodPut, path, admin, `{"disabled":true}`, 200)
	disabled := request(http.MethodGet, path, admin, "", 200)
	if !strings.Contains(string(disabled), `"disabled":true`) {
		t.Fatalf("disabled account not reported: %s", disabled)
	}
	request(http.MethodGet, path, token, "", 401)
	signIn("guest-admin", "old-password", 401)
	request(http.MethodPut, path, admin, `{"disabled":false,"password":"new-password"}`, 200)
	request(http.MethodGet, path, token, "", 401)
	signIn("guest-admin", "old-password", 401)
	signIn("guest-admin", "new-password", 200)
	request(http.MethodPut, path, admin, `{"username":"renamed-admin"}`, 200)
	signIn("guest-admin", "new-password", 401)
	renamed := signIn("renamed-admin", "new-password", 200)
	request(http.MethodDelete, path, admin, "", 200)
	request(http.MethodGet, path, renamed, "", 401)
	request(http.MethodGet, path, admin, "", 404)

	request(http.MethodPut, self, admin, `{"password":"managed-password"}`, 200)
	if err := users.SeedDefaultUsers(); err != nil {
		t.Fatal(err)
	}
	signIn("bootstrap-admin", "test-admin-pass", 401)
	signIn("bootstrap-admin", "managed-password", 200)
}
