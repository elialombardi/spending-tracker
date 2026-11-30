package passkey

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

func TestPasskeyCeremonies(t *testing.T) {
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
	if err := db.AutoMigrate(&user.User{}, &Credential{}, &Ceremony{}); err != nil {
		t.Fatal(err)
	}
	users := user.NewUserService(db)
	tokens := user.NewAuthService(users)
	middleware := user.NewAuthMiddleware(tokens)
	app := fiber.New()
	if err := Register(app, db, users, tokens, middleware, "https://piccis.gwjz.uk", nil); err != nil {
		t.Fatal(err)
	}
	request := func(method, path, body, bearer string, expected int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, "/api/auth/passkeys"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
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
		if res.StatusCode != expected {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.StatusCode, expected, data)
		}
		return data
	}
	type options struct {
		ID      string `json:"id"`
		Options struct {
			Challenge        string `json:"challenge"`
			RPID             string `json:"rpId"`
			UserVerification string `json:"userVerification"`
		} `json:"options"`
	}
	begin := func() options {
		t.Helper()
		var reply options
		data := request(http.MethodPost, "/login/options", "", "", 200)
		if err := json.Unmarshal(data, &reply); err != nil {
			t.Fatal(err)
		}
		if reply.ID == "" || reply.Options.Challenge == "" || reply.Options.RPID != "piccis.gwjz.uk" || reply.Options.UserVerification != "required" {
			t.Fatalf("unexpected options: %s", data)
		}
		return reply
	}
	request(http.MethodPost, "/register/options", "", "", 401)
	first, second := begin(), begin()
	if first.Options.Challenge == second.Options.Challenge {
		t.Fatal("login challenge reused")
	}
	bad := `{"id":"` + first.ID + `","credential":{}}`
	request(http.MethodPost, "/login/verify", bad, "", 400)
	replay := request(http.MethodPost, "/login/verify", bad, "", 400)
	if !strings.Contains(string(replay), "expired or already used") {
		t.Fatalf("challenge was not consumed: %s", replay)
	}
	if err := db.Model(&Ceremony{}).Where("id = ?", second.ID).Update("expires_at", time.Now().Add(-time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	expired := request(http.MethodPost, "/login/verify", `{"id":"`+second.ID+`","credential":{}}`, "", 400)
	if !strings.Contains(string(expired), "expired or already used") {
		t.Fatalf("expired challenge reached verification: %s", expired)
	}
	created, err := users.Create(&user.CreateUserRequest{Username: "tester", Password: "sample-password", Role: "Reader"})
	if err != nil {
		t.Fatal(err)
	}
	token, err := tokens.GenerateToken(&user.User{ID: created.ID, Username: created.Username, Role: created.Role, SessionVersion: created.SessionVersion})
	if err != nil {
		t.Fatal(err)
	}
	request(http.MethodPost, "/register/options", `{"label":"My passkey","password":"wrong"}`, token.AccessToken, 403)
	registration := request(http.MethodPost, "/register/options", `{"label":"My passkey","password":"sample-password"}`, token.AccessToken, 200)
	if !strings.Contains(string(registration), `"residentKey":"required"`) || !strings.Contains(string(registration), `"userVerification":"required"`) {
		t.Fatalf("registration did not require a discoverable, user-verified credential: %s", registration)
	}
	request(http.MethodDelete, "/unknown", "", token.AccessToken, 404)

	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	publicKey, err := webauthncbor.Marshal(webauthncose.EC2PublicKeyData{
		PublicKeyData: webauthncose.PublicKeyData{KeyType: 2, Algorithm: -7},
		Curve:         1, XCoord: privateKey.X.FillBytes(make([]byte, 32)), YCoord: privateKey.Y.FillBytes(make([]byte, 32)),
	})
	if err != nil {
		t.Fatal(err)
	}
	rawID := []byte("virtual-passkey")
	encode := base64.RawURLEncoding.EncodeToString
	key := Credential{ID: encode(rawID), UserID: created.ID, Label: "Virtual key", Value: webauthn.Credential{
		ID: rawID, PublicKey: publicKey, Flags: webauthn.NewCredentialFlags(protocol.FlagUserPresent | protocol.FlagUserVerified),
	}}
	if err := db.Create(&key).Error; err != nil {
		t.Fatal(err)
	}
	verifyBody := func(origin string) string {
		t.Helper()
		pending := begin()
		clientData, err := json.Marshal(map[string]string{"type": "webauthn.get", "challenge": pending.Options.Challenge, "origin": origin})
		if err != nil {
			t.Fatal(err)
		}
		rpHash := sha256.Sum256([]byte("piccis.gwjz.uk"))
		authData := binary.BigEndian.AppendUint32(append(rpHash[:], byte(protocol.FlagUserPresent|protocol.FlagUserVerified)), 1)
		clientHash := sha256.Sum256(clientData)
		digest := sha256.Sum256(append(authData, clientHash[:]...))
		signature, err := ecdsa.SignASN1(rand.Reader, privateKey, digest[:])
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(map[string]any{
			"id": pending.ID,
			"credential": map[string]any{
				"id": key.ID, "rawId": key.ID, "type": "public-key", "clientExtensionResults": map[string]any{},
				"response": map[string]string{
					"clientDataJSON": encode(clientData), "authenticatorData": encode(authData), "signature": encode(signature),
					"userHandle": encode(binary.BigEndian.AppendUint64(nil, uint64(created.ID))),
				},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	request(http.MethodPost, "/login/verify", verifyBody("https://wrong.example"), "", 401)
	session := request(http.MethodPost, "/login/verify", verifyBody("https://piccis.gwjz.uk"), "", 200)
	var signedIn user.AuthTokenResponse
	if err := json.Unmarshal(session, &signedIn); err != nil {
		t.Fatal(err)
	}
	if account, err := tokens.ValidateToken(signedIn.AccessToken); err != nil || account.ID != created.ID {
		t.Fatalf("passkey did not issue a normal session: %v", err)
	}
	request(http.MethodPost, "/login/verify", verifyBody("https://piccis.gwjz.uk"), "", 401)
	request(http.MethodDelete, "/"+key.ID, "", signedIn.AccessToken, 204)
	request(http.MethodPost, "/login/verify", verifyBody("https://piccis.gwjz.uk"), "", 401)
}
