package auth

import (
	"errors"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

// ErrWeakPassword нь нууц үгийн доод шаардлага хангаагүй үед.
var ErrWeakPassword = errors.New("auth: нууц үг шаардлага хангахгүй байна")

// MinPasswordLength — талбайн ажилтан бээлийтэй бичих тул хэт урт шаардахгүй,
// гэхдээ 8-аас багагүй (§42).
const MinPasswordLength = 8

// HashPassword нь bcrypt hash үүсгэнэ.
func HashPassword(plain string, cost int) (string, error) {
	if err := ValidatePasswordStrength(plain); err != nil {
		return "", err
	}
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		cost = 12
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), cost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPassword нь нууц үг тохирч байгаа эсэхийг шалгана.
// Тогтмол хугацаанд ажиллана (bcrypt).
func VerifyPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// ValidatePasswordStrength — доод тал нь 8 тэмдэгт, үсэг ба тоо агуулна.
func ValidatePasswordStrength(plain string) error {
	if len([]rune(plain)) < MinPasswordLength {
		return ErrWeakPassword
	}
	var hasLetter, hasDigit bool
	for _, r := range plain {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return ErrWeakPassword
	}
	return nil
}
