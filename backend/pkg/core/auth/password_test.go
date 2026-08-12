package auth

import "testing"

func TestPasswordHashAndVerify(t *testing.T) {
	const plain = "Talbai@2026"

	hash, err := HashPassword(plain, 10) // тестэд бага cost — хурдан
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == plain {
		t.Fatal("нууц үг ил хадгалагдсан")
	}
	if !VerifyPassword(hash, plain) {
		t.Fatal("зөв нууц үг таарсангүй")
	}
	if VerifyPassword(hash, plain+"x") {
		t.Fatal("буруу нууц үг таарлаа")
	}

	// Ижил нууц үг өөр hash үүсгэнэ (salt)
	hash2, _ := HashPassword(plain, 10)
	if hash == hash2 {
		t.Fatal("salt ашиглаагүй байна")
	}
}

func TestPasswordStrength(t *testing.T) {
	weak := []string{
		"",
		"short1",      // 6 тэмдэгт
		"onlyletters", // тоогүй
		"12345678",    // үсэггүй
		"Талбай",      // богино + тоогүй
	}
	for _, p := range weak {
		if err := ValidatePasswordStrength(p); err == nil {
			t.Errorf("сул нууц үг зөвшөөрөгдсөн: %q", p)
		}
	}

	strong := []string{"Talbai@2026", "brigade12", "Ажилтан2026"} // кирилл ч зөвшөөрнө
	for _, p := range strong {
		if err := ValidatePasswordStrength(p); err != nil {
			t.Errorf("хүчтэй нууц үг татгалзсан: %q (%v)", p, err)
		}
	}
}

func TestHashRejectsWeakPassword(t *testing.T) {
	if _, err := HashPassword("weak", 10); err == nil {
		t.Fatal("сул нууц үгээс hash үүсгэсэн")
	}
}

func TestVerifyWithGarbageHash(t *testing.T) {
	// DB дэх hash эвдэрсэн тохиолдолд panic үүсгэхгүй, зүгээр false
	if VerifyPassword("not-a-bcrypt-hash", "Talbai@2026") {
		t.Fatal("буруу hash-тай таарлаа")
	}
}
