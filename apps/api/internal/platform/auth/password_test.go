package auth

import "testing"

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("PandaMeet123!")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if hash == "PandaMeet123!" {
		t.Fatal("hash must not equal the plain password")
	}
	if err := VerifyPassword(hash, "PandaMeet123!"); err != nil {
		t.Fatalf("VerifyPassword() error = %v", err)
	}
}

func TestHashPasswordRejectsShortPassword(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("HashPassword() error = nil, want error")
	}
}

func TestVerifyPasswordRejectsWrongPassword(t *testing.T) {
	hash, err := HashPassword("PandaMeet123!")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if err := VerifyPassword(hash, "WrongPassword123!"); err == nil {
		t.Fatal("VerifyPassword() error = nil, want error")
	}
}
