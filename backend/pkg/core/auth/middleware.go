package auth

import (
	"errors"
	"slices"

	"github.com/gofiber/fiber/v3"

	"github.com/davaabat/time-attendance/backend/pkg/core/util"
)

// Locals-д хадгалагдах түлхүүрүүд.
const (
	LocalClaims = "claims"
	LocalToken  = "access_token"
)

// SuperRole — үргэлж зөвшөөрөгдөх роль (§5). `core` нь бусад ролийг мэдэхгүй:
// тэдгээр нь домэйн ойлголт бөгөөд `model.Role`-д тодорхойлогдоно.
const SuperRole = "super"

// Authenticate — нэвтэрсэн дурын хэрэглэгч.
//
// Алдааны хариу нь бусад бүх endpoint-тэй ижил ResponseWrapper хэлбэртэй —
// frontend нэг л задлагчтай байна.
func Authenticate(g *GJWT) fiber.Handler {
	return func(c fiber.Ctx) error {
		if _, resp := readClaims(g, c); resp != nil {
			return util.Resolve(c, nil, resp)
		}
		return c.Next()
	}
}

// HasAnyAuthenticate — заасан ролиудын аль нэг (super үргэлж зөвшөөрөгдөнө).
//
// ⚠ Энэ нь ЭХНИЙ шат. Хоёрдугаар шат нь service доторх өгөгдлийн хамрах
// хүрээ (`WHERE site_id IN (...)`) — роль нь "юу хийж болох"-ыг, хамрах
// хүрээ нь "хэний өгөгдлийг"-ийг шийднэ (§5).
func HasAnyAuthenticate(g *GJWT, roles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		claims, resp := readClaims(g, c)
		if resp != nil {
			return util.Resolve(c, nil, resp)
		}
		if claims.Role != SuperRole && !slices.Contains(roles, claims.Role) {
			return util.Resolve(c, nil, new(util.ResponseWrapper).ErrorWithForbidden())
		}
		return c.Next()
	}
}

func readClaims(g *GJWT, c fiber.Ctx) (*Claims, *util.ResponseWrapper) {
	token, err := g.GetToken(c)
	if err != nil {
		return nil, new(util.ResponseWrapper).ErrorWithUnauthorized()
	}

	claims, err := g.Read(c.Context(), token)
	if err != nil {
		switch {
		case errors.Is(err, ErrTokenMissing):
			return nil, new(util.ResponseWrapper).ErrorWithCode(util.ErrTokenExpired)
		case errors.Is(err, ErrInvalidToken):
			return nil, new(util.ResponseWrapper).ErrorWithCode(util.ErrTokenInvalid)
		default:
			// Redis унасан — нэвтрэлт шалгах боломжгүй
			return nil, new(util.ResponseWrapper).ErrorWithCode(util.ErrCache)
		}
	}

	fiber.Locals(c, LocalClaims, claims)
	fiber.Locals(c, LocalToken, token)
	return claims, nil
}

// ClaimsFrom — Locals-оос Claims. Нэвтрээгүй бол nil.
func ClaimsFrom(c fiber.Ctx) *Claims { return fiber.Locals[*Claims](c, LocalClaims) }

// TokenFrom — идэвхтэй access токен (logout-д).
func TokenFrom(c fiber.Ctx) string { return fiber.Locals[string](c, LocalToken) }
