// Package auth нь ECDSA түлхүүрт JWT, opaque access token, RBAC middleware (§42).
//
// Токены загвар:
//
//	login   → JWT (ES256) үүсгэнэ, СЕРВЕР талд Redis-д үлдэнэ
//	        → opaque UUID клиентэд буцаана
//	хүсэлт  → Bearer <uuid> → Redis-ээс JWT → parse → Claims
//
// Ингэснээр токеныг серверээс нэн даруй хүчингүй болгож болно.
package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/davaabat/time-attendance/backend/pkg/core/redism"
)

var (
	ErrInvalidToken = errors.New("auth: токен хүчингүй")
	ErrTokenMissing = errors.New("auth: токен олдсонгүй эсвэл хугацаа дууссан")
)

// Claims — токен доторх мэдээлэл.
//
// SiteIDs / BrigadeIDs нь эрхийн хамрах хүрээ (§5). Хүсэлт бүрт DB-ээс
// уншихгүйн тулд токенд суулгана. Харьяалал өөрчлөгдвөл дахин нэвтрэх
// эсвэл refresh хийхэд шинэчлэгдэнэ.
//
// ⚠ Хувийн нууц мэдээлэл (регистр, утас, байршил) токенд ОРОХГҮЙ.
type Claims struct {
	jwt.RegisteredClaims
	UserID     string   `json:"uid"`
	EmployeeID string   `json:"eid,omitempty"`
	Username   string   `json:"unm"`
	Role       string   `json:"role"`
	SiteIDs    []string `json:"sid,omitempty"`
	BrigadeIDs []string `json:"bid,omitempty"`
}

// session — refresh токенд хадгалагдах мэдээлэл.
type session struct {
	UserID   string `json:"user_id"`
	AccessID string `json:"access_id"`
}

// GJWT — токен үүсгэх, шалгах, хүчингүй болгох.
type GJWT struct {
	private        *ecdsa.PrivateKey
	pub            *ecdsa.PublicKey
	timeout        int // access token, цаг
	refreshTimeout int // refresh token, цаг
	issuer         string
	tk             *redism.RedisClient
}

// New — түлхүүрийг PEM файлаас уншиж GJWT үүсгэнэ.
func New(private, public string, timeout, refreshTimeout int, tk *redism.RedisClient) (*GJWT, error) {
	g := &GJWT{timeout: timeout, refreshTimeout: refreshTimeout, tk: tk, issuer: "time-attendance"}

	key, err := os.ReadFile(private)
	if err != nil {
		return nil, fmt.Errorf("хувийн түлхүүр уншиж чадсангүй (%s): %w", private, err)
	}
	if g.private, err = jwt.ParseECPrivateKeyFromPEM(key); err != nil {
		return nil, err
	}

	key, err = os.ReadFile(public)
	if err != nil {
		return nil, fmt.Errorf("нийтийн түлхүүр уншиж чадсангүй (%s): %w", public, err)
	}
	if g.pub, err = jwt.ParseECPublicKeyFromPEM(key); err != nil {
		return nil, err
	}
	return g, nil
}

// Write — ECDSA P-256 түлхүүрийн хос үүсгэж PEM болгон хадгална.
// `./api -gen-keys` командаар дуудагдана. Production-д түлхүүрийг нэг л
// удаа үүсгээд аюулгүй хадгална — солигдвол бүх сесс тасарна.
func Write(privatePath, publicPath string) error {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(privatePath), 0o700); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(publicPath), 0o700); err != nil {
		return err
	}

	der, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		return err
	}
	// 0600 — зөвхөн эзэмшигч уншина
	if err := os.WriteFile(privatePath,
		pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		return err
	}

	pubDer, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		return err
	}
	return os.WriteFile(publicPath,
		pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDer}), 0o644)
}

// EnsureKeys — түлхүүр байхгүй бол үүсгэнэ. Зөвхөн local/dev орчинд дуудна.
func EnsureKeys(privatePath, publicPath string) (created bool, err error) {
	if _, err := os.Stat(privatePath); err == nil {
		return false, nil
	}
	if err := Write(privatePath, publicPath); err != nil {
		return false, err
	}
	return true, nil
}

func (g *GJWT) AccessTTL() time.Duration {
	if g.timeout <= 0 {
		return 8 * time.Hour
	}
	return time.Duration(g.timeout) * time.Hour
}

func (g *GJWT) RefreshTTL() time.Duration {
	if g.refreshTimeout <= 0 {
		return 30 * 24 * time.Hour
	}
	return time.Duration(g.refreshTimeout) * time.Hour
}

// GeneratePair — access + refresh токен хос үүсгэнэ.
// Клиентэд зөвхөн opaque UUID хоёр очно; JWT нь Redis-д үлдэнэ.
func (g *GJWT) GeneratePair(ctx context.Context, claim *Claims) (accessToken, refreshToken string, expiresAt time.Time, err error) {
	now := time.Now().UTC()
	expiresAt = now.Add(g.AccessTTL())
	accessID := uuid.NewString()

	claim.RegisteredClaims = jwt.RegisteredClaims{
		ID:        accessID,
		Issuer:    g.issuer,
		Subject:   claim.UserID,
		IssuedAt:  jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodES256, claim).SignedString(g.private)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("JWT гарын үсэг зурж чадсангүй: %w", err)
	}
	if err := g.tk.SetKey(ctx, redism.KeyToken+accessID, signed, g.AccessTTL()); err != nil {
		return "", "", time.Time{}, fmt.Errorf("токен хадгалж чадсангүй: %w", err)
	}

	// Refresh нь ЗӨВХӨН хэрэглэгчийн ID-г заана — эрхийн мэдээлэл агуулахгүй.
	// Шинэ токен гаргахдаа хэрэглэгчийг DB-ээс дахин уншина (доорх Refresh-ийн
	// тайлбарыг үз).
	refreshToken = uuid.NewString()
	payload, _ := json.Marshal(session{UserID: claim.UserID, AccessID: accessID})
	if err := g.tk.SetKey(ctx, redism.KeyRefresh+refreshToken, string(payload), g.RefreshTTL()); err != nil {
		return "", "", time.Time{}, fmt.Errorf("refresh токен хадгалж чадсангүй: %w", err)
	}
	return accessID, refreshToken, expiresAt, nil
}

// Read — opaque токеноос Claims гаргана.
func (g *GJWT) Read(ctx context.Context, inToken string) (*Claims, error) {
	if g == nil {
		return nil, ErrInvalidToken
	}
	if inToken == "" {
		return nil, ErrTokenMissing
	}
	signed, err := g.tk.GetKey(ctx, redism.KeyToken+inToken)
	if err != nil {
		if errors.Is(err, redism.ErrNotFound) {
			return nil, ErrTokenMissing
		}
		return nil, err
	}
	return g.parse(signed)
}

func (g *GJWT) parse(signed string) (*Claims, error) {
	claims := new(Claims)
	token, err := jwt.ParseWithClaims(signed, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodECDSA); !ok {
			return nil, fmt.Errorf("гарын үсгийн арга тохирохгүй: %v", t.Header["alg"])
		}
		return g.pub, nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodES256.Alg()}),
		jwt.WithIssuer(g.issuer),
	)
	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// LookupRefresh — refresh токеноос хэрэглэгчийн ID-г олно.
//
// ⚠ Claims-ийг хуучин токеноос ХУУЛАХГҮЙ. Роль эсвэл объектын харьяалал
// өөрчлөгдсөн байж болох тул service давхарга хэрэглэгчийг DB-ээс дахин
// уншиж шинэ Claims угсарна. Эс тэгвээс албан тушаалаас чөлөөлөгдсөн
// хүн refresh хийсээр хуучин эрхээ хадгална.
func (g *GJWT) LookupRefresh(ctx context.Context, refreshToken string) (string, error) {
	if refreshToken == "" {
		return "", ErrTokenMissing
	}
	raw, err := g.tk.GetKey(ctx, redism.KeyRefresh+refreshToken)
	if err != nil {
		if errors.Is(err, redism.ErrNotFound) {
			return "", ErrTokenMissing
		}
		return "", err
	}
	var s session
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return "", ErrInvalidToken
	}
	return s.UserID, nil
}

// Rotate — хуучин refresh (ба түүнд харгалзах access) токеныг устгана.
// Нэг refresh токен зөвхөн НЭГ УДАА ажиллана (rotation, §42).
func (g *GJWT) Rotate(ctx context.Context, refreshToken string) error {
	raw, err := g.tk.GetKey(ctx, redism.KeyRefresh+refreshToken)
	if err != nil {
		if errors.Is(err, redism.ErrNotFound) {
			return nil
		}
		return err
	}
	var s session
	if err := json.Unmarshal([]byte(raw), &s); err == nil && s.AccessID != "" {
		_ = g.tk.DelKey(ctx, redism.KeyToken+s.AccessID)
	}
	return g.tk.DelKey(ctx, redism.KeyRefresh+refreshToken)
}

// Logout — access ба refresh токеныг устгана.
func (g *GJWT) Logout(ctx context.Context, accessToken, refreshToken string) error {
	if accessToken != "" {
		if err := g.tk.DelKey(ctx, redism.KeyToken+accessToken); err != nil {
			return err
		}
	}
	if refreshToken != "" {
		return g.Rotate(ctx, refreshToken)
	}
	return nil
}

// GetToken — хүсэлтээс токеныг салгана.
func (g *GJWT) GetToken(c fiber.Ctx) (string, error) {
	header := c.Get(fiber.HeaderAuthorization)
	const prefix = "Bearer "
	if len(header) > len(prefix) && strings.EqualFold(header[:len(prefix)], prefix) {
		if token := strings.TrimSpace(header[len(prefix):]); token != "" {
			return token, nil
		}
	}
	// SSE/EventSource нь Authorization толгой тавьж чаддаггүй —
	// хяналтын самбарын шууд урсгалд (§33) query параметр ашиглана.
	if t := c.Query("token"); t != "" {
		return t, nil
	}
	return "", ErrTokenMissing
}
