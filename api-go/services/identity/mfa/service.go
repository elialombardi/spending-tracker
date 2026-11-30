package mfa

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/identity/user"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	issuer        = "The Picci's"
	attemptWindow = 5 * time.Minute
	maxAttempts   = 5
	recoveryCount = 10
)

type State struct {
	UserID         uint `gorm:"primaryKey;autoIncrement:false"`
	Secret         []byte
	Pending        []byte
	PendingUntil   time.Time
	PendingVersion uint
	Recovery       []string `gorm:"type:jsonb;serializer:json"`
	LastStep       int64
	Failed         int
	WindowUntil    time.Time
}

func (State) TableName() string { return "authenticator_states" }

type Service struct {
	db    *gorm.DB
	vault cipher.AEAD
	now   func() time.Time
}

func FromEnvironment(db *gorm.DB) (*Service, error) {
	key := os.Getenv("MFA_ENCRYPTION_KEY")
	if key != "" && len(key) < 32 {
		return nil, errors.New("MFA_ENCRYPTION_KEY must be at least 32 bytes")
	}
	if key == "" {
		key = os.Getenv("JWT_SIGNING_KEY")
	}
	return newService(db, key)
}

func newService(db *gorm.DB, key string) (*Service, error) {
	s := &Service{db: db, now: time.Now}
	if len(key) < 32 {
		return s, nil
	}
	derived, err := hkdf.Key(sha256.New, []byte(key), nil, "spending-tracker/totp-secret/v1", 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(derived)
	if err != nil {
		return nil, err
	}
	s.vault, err = cipher.NewGCMWithRandomNonce(block)
	return s, err
}

var (
	errNotConfigured  = errors.New("Authenticator setup is not configured on the server.")
	errAlreadyEnabled = errors.New("Authenticator MFA is already enabled.")
	errNoSetup        = errors.New("Start a new authenticator setup; this one expired or is no longer valid.")
	errNotEnabled     = errors.New("Authenticator MFA is not enabled.")
	errAccountChanged = errors.New("Your account changed. Please sign in again.")
)

func (s *Service) withAccount(ctx context.Context, account *user.User, change func(*gorm.DB, *State) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current user.User
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&current, account.ID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && (current.Disabled || current.SessionVersion != account.SessionVersion)) {
			return errAccountChanged
		}
		if err != nil {
			return err
		}
		state := State{UserID: account.ID}
		if err := tx.Where("user_id = ?", account.ID).Find(&state).Error; err != nil {
			return err
		}
		return change(tx, &state)
	})
}

func (s *Service) begin(ctx context.Context, account *user.User) (*otp.Key, error) {
	if s.vault == nil {
		return nil, errNotConfigured
	}
	key, err := totp.Generate(totp.GenerateOpts{Issuer: issuer, AccountName: account.Username, SecretSize: 20})
	if err != nil {
		return nil, err
	}
	err = s.withAccount(ctx, account, func(tx *gorm.DB, state *State) error {
		if len(state.Secret) != 0 {
			return errAlreadyEnabled
		}
		state.Pending = s.vault.Seal(nil, nil, []byte(key.Secret()), accountBinding(account.ID))
		state.PendingUntil = s.now().Add(10 * time.Minute)
		state.PendingVersion = account.SessionVersion
		return tx.Save(state).Error
	})
	return key, err
}

func accountBinding(id uint) []byte {
	return binary.BigEndian.AppendUint64(nil, uint64(id))
}

func (s *Service) confirm(ctx context.Context, account *user.User, code string) ([]string, error) {
	var codes []string
	var refused error
	err := s.withAccount(ctx, account, func(tx *gorm.DB, state *State) error {
		if len(state.Secret) != 0 {
			return errAlreadyEnabled
		}
		now := s.now()
		if len(state.Pending) == 0 || !now.Before(state.PendingUntil) || state.PendingVersion != account.SessionVersion {
			return errNoSetup
		}
		if !state.canAttempt(now) {
			return user.ErrMFARate
		}
		step, err := s.matchTOTP(state.Pending, state.UserID, code, now, 0)
		if errors.Is(err, user.ErrMFAInvalid) {
			refused = err
			return state.reject(tx)
		}
		if err != nil {
			return err
		}
		var hashes []string
		codes, hashes, err = makeRecoveryCodes()
		if err != nil {
			return err
		}
		state.Secret, state.Recovery, state.LastStep = state.Pending, hashes, step
		state.Pending, state.PendingUntil, state.PendingVersion = nil, time.Time{}, 0
		state.Failed, state.WindowUntil = 0, time.Time{}
		return tx.Save(state).Error
	})
	if err == nil {
		err = refused
	}
	return codes, err
}

func (s *Service) VerifyPasswordSecondFactor(ctx context.Context, account *user.User, code string) error {
	return s.verify(ctx, account, code, false)
}

func (s *Service) verify(ctx context.Context, account *user.User, code string, disable bool) error {
	code = strings.TrimSpace(code)
	var refused error
	err := s.withAccount(ctx, account, func(tx *gorm.DB, state *State) error {
		if len(state.Secret) == 0 {
			if disable {
				return errNotEnabled
			}
			return nil
		}
		if code == "" {
			return user.ErrMFARequired
		}
		now := s.now()
		if !state.canAttempt(now) {
			return user.ErrMFARate
		}
		if recoveryIndex := state.recoveryIndex(code); recoveryIndex >= 0 {
			state.Recovery = append(state.Recovery[:recoveryIndex], state.Recovery[recoveryIndex+1:]...)
		} else {
			step, err := s.matchTOTP(state.Secret, state.UserID, code, now, state.LastStep)
			if errors.Is(err, user.ErrMFAInvalid) {
				refused = err
				return state.reject(tx)
			}
			if err != nil {
				return err
			}
			state.LastStep = step
		}
		if disable {
			return tx.Delete(state).Error
		}
		state.Failed, state.WindowUntil = 0, time.Time{}
		return tx.Save(state).Error
	})
	if err == nil {
		err = refused
	}
	return err
}

func (state *State) canAttempt(now time.Time) bool {
	if !now.Before(state.WindowUntil) {
		state.Failed = 0
		state.WindowUntil = now.Add(attemptWindow)
	}
	return state.Failed < maxAttempts
}

func (state *State) reject(tx *gorm.DB) error {
	state.Failed++
	return tx.Save(state).Error
}

func (s *Service) matchTOTP(encrypted []byte, id uint, code string, now time.Time, last int64) (int64, error) {
	if len(code) != 6 || strings.ContainsFunc(code, func(r rune) bool { return r < '0' || r > '9' }) {
		return 0, user.ErrMFAInvalid
	}
	if s.vault == nil {
		return 0, errNotConfigured
	}
	secret, err := s.vault.Open(nil, nil, encrypted, accountBinding(id))
	if err != nil {
		return 0, fmt.Errorf("decrypt authenticator secret: %w", err)
	}
	step := now.Unix() / 30
	for _, current := range []int64{step, step - 1, step + 1} {
		if current <= last {
			continue
		}
		ok, err := totp.ValidateCustom(code, string(secret), time.Unix(current*30, 0), totp.ValidateOpts{
			Period: 30, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1,
		})
		if err != nil {
			return 0, err
		}
		if ok {
			return current, nil
		}
	}
	return 0, user.ErrMFAInvalid
}

func recoveryHash(code string) string {
	code = strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(code)))
	digest := sha256.Sum256([]byte(code))
	return hex.EncodeToString(digest[:])
}

func (state *State) recoveryIndex(code string) int {
	hash := recoveryHash(code)
	found := -1
	for i, candidate := range state.Recovery {
		if subtle.ConstantTimeCompare([]byte(hash), []byte(candidate)) == 1 {
			found = i
		}
	}
	return found
}

func makeRecoveryCodes() (codes, hashes []string, err error) {
	for range recoveryCount {
		raw := make([]byte, 12)
		if _, err := rand.Read(raw); err != nil {
			return nil, nil, err
		}
		code := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
		codes = append(codes, strings.Join([]string{code[:5], code[5:10], code[10:15], code[15:]}, "-"))
		hashes = append(hashes, recoveryHash(code))
	}
	return codes, hashes, nil
}
