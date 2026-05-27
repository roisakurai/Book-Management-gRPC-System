package helper

import (
	"os"
	"testing"
)

func TestHashPassword(t *testing.T) {
	password := "123456"

	hashedPassword, err := HashPassword(password)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if hashedPassword == password {
		t.Fatal("hashed password should not be same as plain password")
	}
}

func TestCheckPasswordHash(t *testing.T) {
	password := "123456"

	hashedPassword, err := HashPassword(password)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	isValid := CheckPasswordHash(password, hashedPassword)
	if !isValid {
		t.Fatal("expected password to be valid")
	}
}

func TestGenerateAndValidateJWT(t *testing.T) {
	os.Setenv("JWT_SECRET", "testsecret")

	userID := "user-123"

	token, err := GenerateJWT(userID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if token == "" {
		t.Fatal("expected token not empty")
	}

	claims, err := ValidateJWT(token)
	if err != nil {
		t.Fatalf("expected token valid, got %v", err)
	}

	if claims.UserID != userID {
		t.Fatalf("expected userID %s, got %s", userID, claims.UserID)
	}
}
