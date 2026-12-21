package api

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/scrypt"
	"gorm.io/gorm"
)

const (
	sessionCookie       = "session"
	sessionLifetimeDays = 30
	userLocal           = "user"
)

// ---------- passwords ----------
// Format is identical to src/lib/session.ts: "<salt hex>:<scrypt(password, salt-as-text, N=16384 r=8 p=1, 64 bytes) hex>",
// so accounts created by either app can sign in to the other.

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	saltHex := hex.EncodeToString(salt)
	key, err := scrypt.Key([]byte(password), []byte(saltHex), 16384, 8, 1, 64)
	if err != nil {
		return "", err
	}
	return saltHex + ":" + hex.EncodeToString(key), nil
}

func verifyPassword(password, stored string) bool {
	salt, hash, ok := strings.Cut(stored, ":")
	if !ok || salt == "" || hash == "" {
		return false
	}
	want, err := hex.DecodeString(hash)
	if err != nil {
		return false
	}
	got, err := scrypt.Key([]byte(password), []byte(salt), 16384, 8, 1, 64)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(want, got) == 1
}

// ---------- sessions ----------

func (s *Server) institutionName() (string, bool) {
	var settings InstitutionSettings
	if err := s.db.First(&settings, 1).Error; err != nil {
		return "", false
	}
	return settings.InstitutionName, true
}

func (s *Server) createSession(c *fiber.Ctx, userID int64) error {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	token := hex.EncodeToString(raw)
	expires := time.Now().UTC().Add(sessionLifetimeDays * 24 * time.Hour)
	// Same text format as JS toISOString(): comparisons in SQL are plain string comparisons.
	if err := s.db.Create(&Session{Token: token, UserID: userID, ExpiresAt: expires.Format("2006-01-02T15:04:05.000Z")}).Error; err != nil {
		return err
	}
	// On a local network (http://10.x.x.x) a secure cookie is never stored; mark secure only for HTTPS requests.
	proto := strings.TrimSpace(strings.Split(c.Get("X-Forwarded-Proto"), ",")[0])
	c.Cookie(&fiber.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HTTPOnly: true,
		SameSite: "Lax",
		Secure:   proto == "https" || c.Protocol() == "https",
	})
	return nil
}

func (s *Server) currentUser(c *fiber.Ctx) (*User, error) {
	token := c.Cookies(sessionCookie)
	if token == "" {
		return nil, nil
	}
	var u User
	err := s.db.Table("sessions o").Select("k.*").
		Joins("JOIN users k ON k.id = o.user_id").
		Where("o.token = ? AND o.expires_at > ? AND k.is_active = 1", token, time.Now().UTC().Format("2006-01-02T15:04:05.000Z")).
		Take(&u).Error
	if isNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// requireUser: 409 until the institution is set up, 401 without a valid session.
func (s *Server) requireUser(c *fiber.Ctx) error {
	if _, ok := s.institutionName(); !ok {
		return fail(c, fiber.StatusConflict, "Kurum kurulumu tamamlanmadı.")
	}
	u, err := s.currentUser(c)
	if err != nil {
		return err
	}
	if u == nil {
		return fail(c, fiber.StatusUnauthorized, "Oturum açın.")
	}
	c.Locals(userLocal, u)
	return c.Next()
}

func (s *Server) requireAdmin(c *fiber.Ctx) error {
	if !userOf(c).isAdmin() {
		return fail(c, fiber.StatusForbidden, "Bu işlem için yönetici olmalısınız.")
	}
	return c.Next()
}

func userOf(c *fiber.Ctx) *User { return c.Locals(userLocal).(*User) }

// ---------- handlers ----------

type loginAttempt struct {
	count       int
	lockedUntil time.Time
}

func (s *Server) authStatus(c *fiber.Ctx) error {
	name, ok := s.institutionName()
	u, err := s.currentUser(c)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"setupComplete": ok, "institutionName": name, "user": u})
}

func (s *Server) me(c *fiber.Ctx) error {
	name, _ := s.institutionName()
	return c.JSON(fiber.Map{"user": userOf(c), "institutionName": name})
}

type setupBody struct {
	InstitutionName      string `json:"institutionName"`
	FirstName            string `json:"firstName"`
	LastName             string `json:"lastName"`
	Username             string `json:"username"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"passwordConfirmation"`
}

func validUsername(u string) bool {
	if len(u) < 3 || len(u) > 30 {
		return false
	}
	for _, r := range u {
		if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '.' {
			return false
		}
	}
	return true
}

const usernameMsg = "3–30 karakter; küçük harf, rakam ve nokta."

func (s *Server) completeSetup(c *fiber.Ctx) error {
	if _, ok := s.institutionName(); ok {
		return fail(c, fiber.StatusConflict, "Kurulum zaten tamamlandı.")
	}
	var b setupBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	b.InstitutionName = strings.TrimSpace(b.InstitutionName)
	b.FirstName, b.LastName = strings.TrimSpace(b.FirstName), strings.TrimSpace(b.LastName)
	b.Username = strings.ToLower(strings.TrimSpace(b.Username))

	v := newValidation()
	if runeLen(b.InstitutionName) < 3 {
		v.field("institutionName", "Kurum adını girin.")
	}
	v.field("firstName", nameError(b.FirstName, "Ad"))
	v.field("lastName", nameError(b.LastName, "Soyad"))
	if !validUsername(b.Username) {
		v.field("username", usernameMsg)
	}
	if runeLen(b.Password) < 8 {
		v.field("password", "Şifre en az 8 karakter olmalı.")
	}
	if b.Password != b.PasswordConfirmation {
		v.field("passwordConfirmation", "Şifreler aynı değil.")
	}
	if !v.ok() {
		return v.respond(c)
	}

	hash, err := hashPassword(b.Password)
	if err != nil {
		return err
	}
	admin := User{FirstName: b.FirstName, LastName: b.LastName, Username: b.Username, PasswordHash: hash, Role: "admin", IsActive: 1}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&admin).Error; err != nil {
			return err
		}
		return tx.Create(&InstitutionSettings{ID: 1, InstitutionName: b.InstitutionName}).Error
	})
	if err != nil {
		return err
	}
	if err := s.createSession(c, admin.ID); err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"ok": true})
}

type loginBody struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

const tooManyAttempts = "Çok fazla deneme. 5 dakika sonra tekrar deneyin."

// logIn: at most 5 failed attempts per username, then a 5 minute lock (in memory, like the Next.js app).
func (s *Server) logIn(c *fiber.Ctx) error {
	var b loginBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	username := strings.ToLower(strings.TrimSpace(b.Username))
	if username == "" || b.Password == "" {
		return formFail(c, "Kullanıcı adı ve şifre boş olamaz.")
	}

	s.loginMu.Lock()
	attempt := s.loginAttempts[username]
	s.loginMu.Unlock()
	if attempt.lockedUntil.After(time.Now()) {
		return formFail(c, tooManyAttempts)
	}

	var account User
	err := s.db.Where("username = ? AND is_active = 1", username).Take(&account).Error
	if err != nil && !isNotFound(err) {
		return err
	}
	if isNotFound(err) || !verifyPassword(b.Password, account.PasswordHash) {
		count := attempt.count + 1
		s.loginMu.Lock()
		if count >= 5 {
			s.loginAttempts[username] = loginAttempt{lockedUntil: time.Now().Add(5 * time.Minute)}
		} else {
			s.loginAttempts[username] = loginAttempt{count: count}
		}
		s.loginMu.Unlock()
		if count >= 5 {
			return formFail(c, tooManyAttempts)
		}
		return formFail(c, "Kullanıcı adı veya şifre hatalı.")
	}
	s.loginMu.Lock()
	delete(s.loginAttempts, username)
	s.loginMu.Unlock()
	if err := s.createSession(c, account.ID); err != nil {
		return err
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (s *Server) logOut(c *fiber.Ctx) error {
	if token := c.Cookies(sessionCookie); token != "" {
		if err := s.db.Where("token = ?", token).Delete(&Session{}).Error; err != nil {
			return err
		}
	}
	c.ClearCookie(sessionCookie)
	return c.JSON(fiber.Map{"ok": true})
}

type passwordBody struct {
	CurrentPassword      string `json:"currentPassword"`
	NewPassword          string `json:"newPassword"`
	PasswordConfirmation string `json:"passwordConfirmation"`
}

func (s *Server) changePassword(c *fiber.Ctx) error {
	var b passwordBody
	if err := parseBody(c, &b); err != nil {
		return err
	}
	v := newValidation()
	if runeLen(b.NewPassword) < 8 {
		v.field("newPassword", "Şifre en az 8 karakter olmalı.")
	}
	if b.NewPassword != b.PasswordConfirmation {
		v.field("passwordConfirmation", "Şifreler aynı değil.")
	}
	if !v.ok() {
		return v.respond(c)
	}
	u := userOf(c)
	var stored User
	if err := s.db.Select("password_hash").First(&stored, u.ID).Error; err != nil || !verifyPassword(b.CurrentPassword, stored.PasswordHash) {
		v.field("currentPassword", "Mevcut şifre hatalı.")
		return v.respond(c)
	}
	hash, err := hashPassword(b.NewPassword)
	if err != nil {
		return err
	}
	if err := s.db.Model(&User{}).Where("id = ?", u.ID).Update("password_hash", hash).Error; err != nil {
		return err
	}
	return c.JSON(fiber.Map{"ok": true})
}
