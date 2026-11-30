package mfa

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/gofiber/fiber/v3"
	"github.com/pquerna/otp/totp"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

func TestAuthenticatorEnrollmentPasswordLoginAndRecovery(t *testing.T) {
	conn, err := sql.Open("sqlite", ":memory:")
	must(t, err)
	t.Cleanup(func() { conn.Close() })
	conn.SetMaxOpenConns(1)
	db, err := gorm.Open(sqlite.New(sqlite.Config{Conn: conn}), &gorm.Config{})
	must(t, err)
	must(t, db.AutoMigrate(&user.User{}, &State{}))
	users := user.NewUserService(db)
	account, err := users.Create(&user.CreateUserRequest{Username: "test-reader", Password: "sample-password", Role: "Reader"})
	must(t, err)
	factors, err := newService(db, strings.Repeat("x", 32))
	must(t, err)
	now := time.Unix(1_800_000_000, 0)
	factors.now = func() time.Time { return now }
	auth := user.NewAuthService(users)
	middleware := user.NewAuthMiddleware(auth)
	app := fiber.New()
	user.NewUserHandler(users, auth).WithSecondFactor(factors).SetupRoutes(app, middleware)
	factors.RegisterRoutes(app, users, middleware)

	request := func(method, path, token string, input map[string]string, status int) []byte {
		t.Helper()
		body, err := json.Marshal(input)
		must(t, err)
		req := httptest.NewRequest(method, "/api/auth"+path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := app.Test(req)
		must(t, err)
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		must(t, err)
		if res.StatusCode != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.StatusCode, status, data)
		}
		return data
	}
	login := func(code string, status int) []byte {
		t.Helper()
		return request("POST", "/login", "", map[string]string{"username": "test-reader", "password": "sample-password", "code": code}, status)
	}
	assertCode := func(response []byte, code string) {
		t.Helper()
		if !bytes.Contains(response, []byte(`"code":"`+code+`"`)) || bytes.Contains(response, []byte("access_token")) {
			t.Fatalf("wrong MFA response: %s", response)
		}
	}
	var session user.AuthTokenResponse
	must(t, json.Unmarshal(login("", 200), &session))
	token := session.AccessToken
	request("POST", "/mfa/setup", "", nil, 401)
	request("POST", "/mfa/setup", token, map[string]string{"password": "wrong"}, 403)
	var setup struct{ Secret, QR string }
	must(t, json.Unmarshal(request("POST", "/mfa/setup", token, map[string]string{"password": "sample-password"}, 200), &setup))
	if setup.Secret == "" || setup.QR == "" {
		t.Fatal("setup did not return a key and QR code")
	}
	login("", 200) // Starting setup alone does not turn MFA on.
	generateCode := func() string {
		t.Helper()
		code, err := totp.GenerateCode(setup.Secret, now)
		must(t, err)
		return code
	}
	var recovery struct{ RecoveryCodes []string }
	setupCode := generateCode()
	must(t, json.Unmarshal(request("POST", "/mfa/confirm", token, map[string]string{"code": setupCode}, 200), &recovery))
	if len(recovery.RecoveryCodes) != 10 {
		t.Fatal("MFA enrollment did not return ten recovery codes")
	}
	var state State
	must(t, db.First(&state, "user_id = ?", account.ID).Error)
	if bytes.Contains(state.Secret, []byte(setup.Secret)) || state.Recovery[0] == recovery.RecoveryCodes[0] || len(state.Pending) != 0 {
		t.Fatal("active state retained cleartext or unfinished setup material")
	}
	assertCode(login("", 401), "MFA_REQUIRED")
	assertCode(login(setupCode, 401), "MFA_INVALID")
	now = now.Add(30 * time.Second)
	code := generateCode()
	login(code, 200)
	assertCode(login(code, 401), "MFA_INVALID")
	login(recovery.RecoveryCodes[0], 200)
	assertCode(login(recovery.RecoveryCodes[0], 401), "MFA_INVALID")
	status := request("GET", "/mfa", token, nil, 200)
	if !bytes.Contains(status, []byte(`"recoveryCodesRemaining":9`)) || bytes.Contains(status, []byte(recovery.RecoveryCodes[1])) {
		t.Fatalf("status leaked codes or reported the wrong count: %s", status)
	}
	for range 4 {
		assertCode(login("invalid", 401), "MFA_INVALID")
	}
	assertCode(login(recovery.RecoveryCodes[1], 429), "MFA_RATE_LIMITED")
	now = now.Add(attemptWindow + time.Second)
	request("POST", "/mfa/disable", token, map[string]string{"password": "sample-password", "code": recovery.RecoveryCodes[1]}, 204)
	login("", 200)
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
