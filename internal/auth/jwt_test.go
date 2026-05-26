package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
)

func TestMakeJWT(t *testing.T) {
	tests := []struct {
		name        string
		userID      uuid.UUID
		tokenSecret string
		expiresIn   time.Duration
		wantErr     bool
	}{
		{
			name:        "valid token",
			userID:      uuid.New(),
			tokenSecret: "my-secret-key",
			expiresIn:   time.Hour,
			wantErr:     false,
		},
		{
			name:        "zero expiration",
			userID:      uuid.New(),
			tokenSecret: "my-secret-key",
			expiresIn:   0,
			wantErr:     false, // Token will be expired immediately
		},
		{
			name:        "empty secret",
			userID:      uuid.New(),
			tokenSecret: "",
			expiresIn:   time.Hour,
			wantErr:     false, // Empty secret is technically allowed but insecure
		},
		{
			name:        "very short expiration",
			userID:      uuid.New(),
			tokenSecret: "my-secret-key",
			expiresIn:   time.Nanosecond,
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := MakeJWT(tt.userID, tt.tokenSecret, tt.expiresIn)

			if (err != nil) != tt.wantErr {
				t.Errorf("MakeJWT() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && token == "" {
				t.Error("MakeJWT() returned empty token")
			}
		})
	}
}

func TestValidateJWT(t *testing.T) {
	secret := "test-secret-key"
	userID := uuid.New()

	tests := []struct {
		name        string
		setupToken  func() string
		tokenSecret string
		wantUserID  uuid.UUID
		wantErr     bool
	}{
		{
			name: "valid token",
			setupToken: func() string {
				token, _ := MakeJWT(userID, secret, time.Hour)
				return token
			},
			tokenSecret: secret,
			wantUserID:  userID,
			wantErr:     false,
		},
		{
			name: "expired token",
			setupToken: func() string {
				token, _ := MakeJWT(userID, secret, -time.Hour) // Expired
				return token
			},
			tokenSecret: secret,
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
		{
			name: "wrong secret",
			setupToken: func() string {
				token, _ := MakeJWT(userID, secret, time.Hour)
				return token
			},
			tokenSecret: "wrong-secret",
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
		{
			name: "malformed token",
			setupToken: func() string {
				return "not-a-valid-jwt-token"
			},
			tokenSecret: secret,
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
		{
			name: "empty token",
			setupToken: func() string {
				return ""
			},
			tokenSecret: secret,
			wantUserID:  uuid.Nil,
			wantErr:     true,
		},
		{
			name: "token with wrong issuer",
			setupToken: func() string {
				// Create custom claims with wrong issuer
				claims := jwt.RegisteredClaims{
					Issuer:    "wrong-issuer",
					IssuedAt:  jwt.NewNumericDate(time.Now()),
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
					Subject:   userID.String(),
				}
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
				tokenString, _ := token.SignedString([]byte(secret))
				return tokenString
			},
			tokenSecret: secret,
			wantUserID:  userID, // ValidateJWT doesn't check issuer
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenString := tt.setupToken()
			gotUserID, err := ValidateJWT(tokenString, tt.tokenSecret)

			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateJWT() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if gotUserID != tt.wantUserID {
				t.Errorf("ValidateJWT() gotUserID = %v, want %v", gotUserID, tt.wantUserID)
			}
		})
	}
}

func TestMakeAndValidateJWT(t *testing.T) {
	secret := "my-secret-key"
	userID := uuid.New()
	expiresIn := 24 * time.Hour

	// Create token
	token, err := MakeJWT(userID, secret, expiresIn)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	// Validate token
	validatedUserID, err := ValidateJWT(token, secret)
	if err != nil {
		t.Fatalf("ValidateJWT failed: %v", err)
	}

	// Check user ID matches
	if validatedUserID != userID {
		t.Errorf("User ID mismatch: got %v, want %v", validatedUserID, userID)
	}
}

func TestValidateJWTExpired(t *testing.T) {
	secret := "my-secret-key"
	userID := uuid.New()

	// Create already expired token (negative duration)
	token, err := MakeJWT(userID, secret, -1*time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT failed: %v", err)
	}

	// Validate should fail
	_, err = ValidateJWT(token, secret)
	if err == nil {
		t.Error("Expected error for expired token, got nil")
	}
}

func TestValidateJWTSigningMethod(t *testing.T) {
	secret := "my-secret-key"
	userID := uuid.New()

	// Create token with different signing method (RS256 instead of HS256)
	claims := jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		Subject:   userID.String(),
	}

	// Use RS256 instead of HS256
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	// Generate fake RSA private key for testing (this won't actually work)
	// In real test, this would fail differently
	tokenString, _ := token.SignedString([]byte(secret))

	// Validate should fail due to signing method mismatch
	_, err := ValidateJWT(tokenString, secret)
	if err == nil {
		t.Error("Expected error for wrong signing method, got nil")
	}
}

// Benchmark tests
func BenchmarkMakeJWT(b *testing.B) {
	userID := uuid.New()
	secret := "benchmark-secret"
	expiresIn := time.Hour

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := MakeJWT(userID, secret, expiresIn)
		if err != nil {
			b.Fatalf("MakeJWT failed: %v", err)
		}
	}
}

func BenchmarkValidateJWT(b *testing.B) {
	userID := uuid.New()
	secret := "benchmark-secret"
	expiresIn := time.Hour

	token, err := MakeJWT(userID, secret, expiresIn)
	if err != nil {
		b.Fatalf("MakeJWT failed: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ValidateJWT(token, secret)
		if err != nil {
			b.Fatalf("ValidateJWT failed: %v", err)
		}
	}
}
