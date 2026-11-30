package passkey

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	ceremonyTTL = 5 * time.Minute
	maxKeys     = 20
)

type Credential struct {
	ID        string              `gorm:"primaryKey" json:"id"`
	UserID    uint                `gorm:"not null;index" json:"-"`
	Label     string              `gorm:"size:80;not null" json:"label"`
	CreatedAt time.Time           `json:"createdAt"`
	Value     webauthn.Credential `gorm:"type:jsonb;serializer:json;not null" json:"-"`
}

func (Credential) TableName() string { return "passkey_credentials" }

type Ceremony struct {
	ID             string `gorm:"primaryKey"`
	Kind           string
	UserID         uint
	SessionVersion uint
	Label          string
	ExpiresAt      time.Time            `gorm:"not null;index"`
	Data           webauthn.SessionData `gorm:"type:jsonb;serializer:json;not null"`
}

func (Ceremony) TableName() string { return "passkey_ceremonies" }

type account struct {
	user.User
	credentials []webauthn.Credential
}

func (a account) WebAuthnID() []byte                         { return binary.BigEndian.AppendUint64(nil, uint64(a.ID)) }
func (a account) WebAuthnName() string                       { return a.Username }
func (a account) WebAuthnDisplayName() string                { return a.Username }
func (a account) WebAuthnCredentials() []webauthn.Credential { return a.credentials }

type handler struct {
	db     *gorm.DB
	web    *webauthn.WebAuthn
	users  user.UserService
	auth   user.AuthService
	factor user.SecondFactor
}

func Register(app *fiber.App, db *gorm.DB, users user.UserService, auth user.AuthService, middleware *user.AuthMiddleware, origin string, factor user.SecondFactor) error {
	origin = strings.TrimSuffix(strings.TrimSpace(origin), "/")
	group := app.Group("/api/auth/passkeys")
	if origin == "" {
		group.Get("/configuration", func(c fiber.Ctx) error { return c.JSON(fiber.Map{"enabled": false}) })
		return nil
	}
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.ForceQuery || u.RawQuery != "" ||
		strings.Contains(origin, "#") || (u.Scheme != "https" && !(u.Scheme == "http" && u.Hostname() == "localhost")) {
		return errors.New("PASSKEY_ORIGIN must be an HTTPS origin or an HTTP localhost origin")
	}
	timeout := webauthn.TimeoutConfig{Enforce: true, Timeout: ceremonyTTL, TimeoutUVD: ceremonyTTL}
	resident := true
	web, err := webauthn.New(&webauthn.Config{
		RPID: u.Hostname(), RPDisplayName: "The Picci's", RPOrigins: []string{origin},
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey: protocol.ResidentKeyRequirementRequired, RequireResidentKey: &resident,
			UserVerification: protocol.VerificationRequired,
		},
		Timeouts: webauthn.TimeoutsConfig{Registration: timeout, Login: timeout},
	})
	if err != nil {
		return err
	}
	h := &handler{db: db, web: web, users: users, auth: auth, factor: factor}
	group.Get("/configuration", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderCacheControl, "no-store")
		return c.JSON(fiber.Map{"enabled": true, "origin": origin})
	})
	publicLimit := limiter.New(limiter.Config{Max: 60, Expiration: time.Minute})
	group.Post("/login/options", publicLimit, h.loginOptions)
	group.Post("/login/verify", publicLimit, h.loginVerify)
	group.Get("/", middleware.Authenticate, h.list)
	group.Delete("/:id", middleware.Authenticate, h.remove)
	group.Post("/register/options", middleware.Authenticate, publicLimit, h.registerOptions)
	group.Post("/register/verify", middleware.Authenticate, publicLimit, h.registerVerify)
	return nil
}

func (h *handler) options(c fiber.Ctx, ceremony Ceremony, data *webauthn.SessionData, options any) error {
	ceremony.ID = uuid.NewString()
	ceremony.ExpiresAt, ceremony.Data = data.Expires, *data
	db := h.db.WithContext(c.Context())
	if err := db.Where("expires_at <= ?", time.Now()).Delete(&Ceremony{}).Error; err != nil {
		return serverError(c, err)
	}
	if err := db.Create(&ceremony).Error; err != nil {
		return serverError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(fiber.Map{"id": ceremony.ID, "options": options})
}

func (h *handler) consume(c fiber.Ctx, kind string, userID uint) (Ceremony, json.RawMessage, error) {
	var in struct {
		ID         uuid.UUID       `json:"id"`
		Credential json.RawMessage `json:"credential"`
	}
	var ceremony Ceremony
	if err := c.Bind().JSON(&in); err != nil || in.ID == uuid.Nil || len(in.Credential) == 0 {
		return ceremony, nil, fiber.ErrBadRequest
	}
	result := h.db.WithContext(c.Context()).Clauses(clause.Returning{}).
		Where("id = ? AND kind = ? AND user_id = ? AND expires_at > ?", in.ID.String(), kind, userID, time.Now()).
		Delete(&ceremony)
	if result.Error != nil {
		return ceremony, nil, result.Error
	}
	if result.RowsAffected != 1 {
		return ceremony, nil, fiber.NewError(fiber.StatusBadRequest, "Passkey request expired or already used. Please try again.")
	}
	return ceremony, in.Credential, nil
}

func accountID(c fiber.Ctx) uint {
	id, _ := c.Locals(user.UserIDKey).(uint)
	return id
}

func failure(c fiber.Ctx, code int, message string) error {
	return c.Status(code).JSON(fiber.Map{"message": message})
}

func serverError(c fiber.Ctx, err error) error {
	log.Printf("Passkeys: %v", err)
	return failure(c, fiber.StatusInternalServerError, "Unable to complete the passkey request.")
}

func consumeError(c fiber.Ctx, err error) error {
	var input *fiber.Error
	if errors.As(err, &input) {
		return failure(c, input.Code, input.Message)
	}
	return serverError(c, err)
}

func getAccount(db *gorm.DB, id uint, lock bool) (account, error) {
	var a account
	if lock {
		db = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := db.First(&a.User, "id = ? AND disabled = ?", id, false).Error
	return a, err
}

func (h *handler) list(c fiber.Ctx) error {
	rows := []Credential{}
	if err := h.db.WithContext(c.Context()).Select("id", "label", "created_at").
		Where("user_id = ?", accountID(c)).Order("created_at DESC").Find(&rows).Error; err != nil {
		return serverError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(rows)
}

func (h *handler) remove(c fiber.Ctx) error {
	result := h.db.WithContext(c.Context()).Where("id = ? AND user_id = ?", c.Params("id"), accountID(c)).Delete(&Credential{})
	if result.Error != nil {
		return serverError(c, result.Error)
	}
	if result.RowsAffected == 0 {
		return failure(c, fiber.StatusNotFound, "Passkey not found.")
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *handler) registerOptions(c fiber.Ctx) error {
	var in struct{ Label, Password, Code string }
	if err := c.Bind().JSON(&in); err != nil {
		return failure(c, fiber.StatusBadRequest, "Invalid passkey request.")
	}
	in.Label = strings.TrimSpace(in.Label)
	if in.Label == "" || len(in.Label) > 80 || in.Password == "" || len(in.Code) > 64 {
		return failure(c, fiber.StatusBadRequest, "Enter a passkey name (up to 80 bytes) and your account password.")
	}
	username, _ := c.Locals(user.UsernameKey).(string)
	u, err := h.users.Authenticate(username, in.Password)
	if err != nil || u.ID != accountID(c) {
		return failure(c, fiber.StatusForbidden, "Password confirmation failed.")
	}
	if h.factor != nil {
		if err := h.factor.VerifyPasswordSecondFactor(c.Context(), u, in.Code); err != nil {
			return user.RespondSecondFactorError(c, err, fiber.StatusBadRequest)
		}
	}
	rows := []Credential{}
	if err := h.db.WithContext(c.Context()).Where("user_id = ?", u.ID).Find(&rows).Error; err != nil {
		return serverError(c, err)
	}
	if len(rows) >= maxKeys {
		return failure(c, fiber.StatusConflict, "Remove an existing passkey before adding another.")
	}
	a := account{User: *u}
	exclude := make([]protocol.CredentialDescriptor, 0, len(rows))
	for _, row := range rows {
		exclude = append(exclude, row.Value.Descriptor())
	}
	creation, data, err := h.web.BeginRegistration(a, webauthn.WithExclusions(exclude))
	if err != nil {
		return serverError(c, err)
	}
	return h.options(c, Ceremony{Kind: "register", UserID: u.ID, SessionVersion: u.SessionVersion, Label: in.Label}, data, creation.Response)
}

var errInvalid = errors.New("invalid or no longer active passkey")
var errKeyLimit = errors.New("passkey limit reached")

func (h *handler) registerVerify(c fiber.Ctx) error {
	id := accountID(c)
	ceremony, raw, err := h.consume(c, "register", id)
	if err != nil {
		return consumeError(c, err)
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(raw)
	if err != nil {
		return failure(c, fiber.StatusBadRequest, "Invalid passkey response.")
	}
	err = h.db.WithContext(c.Context()).Transaction(func(tx *gorm.DB) error {
		a, err := getAccount(tx, id, true)
		if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && a.SessionVersion != ceremony.SessionVersion) {
			return errInvalid
		}
		if err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&Credential{}).Where("user_id = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count >= maxKeys {
			return errKeyLimit
		}
		key, err := h.web.CreateCredential(a, ceremony.Data, parsed)
		if err != nil {
			return errInvalid
		}
		row := Credential{ID: base64.RawURLEncoding.EncodeToString(key.ID), UserID: id, Label: ceremony.Label, Value: *key}
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&row)
		if result.Error == nil && result.RowsAffected != 1 {
			return errInvalid
		}
		return result.Error
	})
	switch {
	case errors.Is(err, errInvalid):
		return failure(c, fiber.StatusBadRequest, "Could not verify or add this passkey. Please try again.")
	case errors.Is(err, errKeyLimit):
		return failure(c, fiber.StatusConflict, "Remove an existing passkey before adding another.")
	case err != nil:
		return serverError(c, err)
	default:
		return c.SendStatus(fiber.StatusNoContent)
	}
}

func (h *handler) loginOptions(c fiber.Ctx) error {
	assertion, data, err := h.web.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return serverError(c, err)
	}
	return h.options(c, Ceremony{Kind: "login"}, data, assertion.Response)
}

func (h *handler) loginVerify(c fiber.Ctx) error {
	ceremony, raw, err := h.consume(c, "login", 0)
	if err != nil {
		return consumeError(c, err)
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(raw)
	if err != nil {
		return failure(c, fiber.StatusBadRequest, "Invalid passkey response.")
	}
	reply, err := h.verify(c.Context(), ceremony.Data, parsed)
	if errors.Is(err, errInvalid) || errors.Is(err, gorm.ErrRecordNotFound) {
		return failure(c, fiber.StatusUnauthorized, "Passkey sign-in failed. Try another passkey or use your password.")
	}
	if err != nil {
		return serverError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(reply)
}

func (h *handler) verify(ctx context.Context, data webauthn.SessionData, parsed *protocol.ParsedCredentialAssertionData) (*user.AuthTokenResponse, error) {
	var reply *user.AuthTokenResponse
	err := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var key Credential
		credentialID := base64.RawURLEncoding.EncodeToString(parsed.RawID)
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&key, "id = ?", credentialID).Error; err != nil {
			return err
		}
		a, err := getAccount(tx, key.UserID, true)
		if err != nil {
			return err
		}
		a.credentials = []webauthn.Credential{key.Value}
		resolve := func(_, _ []byte) (webauthn.User, error) { return a, nil }
		_, updated, err := h.web.ValidatePasskeyLogin(resolve, data, parsed)
		if err != nil || updated.Authenticator.CloneWarning {
			return errInvalid
		}
		key.Value = *updated
		if err := tx.Save(&key).Error; err != nil {
			return err
		}
		reply, err = h.auth.GenerateToken(&a.User)
		return err
	})
	return reply, err
}
