package auth

import (
	"strings"
	"testing"
)

func TestHashPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{
			name:     "valid password",
			password: "mySecurePassword123!",
			wantErr:  false,
		},
		{
			name:     "empty password",
			password: "",
			wantErr:  false,
		},
		{
			name:     "long password",
			password: "thisIsAVeryLongPasswordThatExceedsTypicalLengthRequirementsAndShouldStillWorkProperly1234567890!@#$%^&*()",
			wantErr:  false,
		},
		{
			name:     "password with special characters",
			password: "P@ssw0rd!@#$%^&*()_+",
			wantErr:  false,
		},
		{
			name:     "password with unicode",
			password: "密码123你好世界",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := HashPassword(tt.password)

			if (err != nil) != tt.wantErr {
				t.Errorf("HashPassword() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if hash == "" {
					t.Error("HashPassword() returned empty hash")
				}

				// Hash should be a non-empty string
				if len(hash) == 0 {
					t.Error("HashPassword() returned zero-length hash")
				}
			}
		})
	}
}

func TestCheckPasswordHash(t *testing.T) {
	// First, create some test hashes
	password1 := "testPassword123"
	hash1, err := HashPassword(password1)
	if err != nil {
		t.Fatalf("Failed to create test hash: %v", err)
	}

	password2 := "anotherPassword!@#"
	hash2, err := HashPassword(password2)
	if err != nil {
		t.Fatalf("Failed to create test hash: %v", err)
	}

	tests := []struct {
		name     string
		password string
		hash     string
		want     bool
		wantErr  bool
	}{
		{
			name:     "correct password",
			password: password1,
			hash:     hash1,
			want:     true,
			wantErr:  false,
		},
		{
			name:     "incorrect password",
			password: "wrongPassword",
			hash:     hash1,
			want:     false,
			wantErr:  false,
		},
		{
			name:     "correct password for second hash",
			password: password2,
			hash:     hash2,
			want:     true,
			wantErr:  false,
		},
		{
			name:     "empty password with valid hash",
			password: "",
			hash:     hash1,
			want:     false,
			wantErr:  false,
		},
		{
			name:     "valid password with invalid hash format",
			password: password1,
			hash:     "invalidHashFormat",
			want:     false,
			wantErr:  true, // argon2id.ComparePasswordAndHash should return error for invalid hash
		},
		{
			name:     "empty password with invalid hash",
			password: "",
			hash:     "",
			want:     false,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CheckPasswordHash(tt.password, tt.hash)

			if (err != nil) != tt.wantErr {
				t.Errorf("CheckPasswordHash() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.want {
				t.Errorf("CheckPasswordHash() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHashPasswordConsistency(t *testing.T) {
	password := "consistentPassword123"

	// Hash the same password twice
	hash1, err := HashPassword(password)
	if err != nil {
		t.Fatalf("First hash failed: %v", err)
	}

	hash2, err := HashPassword(password)
	if err != nil {
		t.Fatalf("Second hash failed: %v", err)
	}

	// Different passwords should produce different hashes
	if hash1 == hash2 {
		t.Error("Same password produced identical hashes - salt might not be working properly")
	}

	// Both hashes should verify the original password
	match1, err := CheckPasswordHash(password, hash1)
	if err != nil || !match1 {
		t.Errorf("First hash failed verification: match=%v, err=%v", match1, err)
	}

	match2, err := CheckPasswordHash(password, hash2)
	if err != nil || !match2 {
		t.Errorf("Second hash failed verification: match=%v, err=%v", match2, err)
	}
}

func TestCheckPasswordHashEdgeCases(t *testing.T) {
	// Create REAL valid hashes for testing
	validPassword := "testPassword123"
	validHash, err := HashPassword(validPassword)
	if err != nil {
		t.Fatalf("Failed to create valid hash: %v", err)
	}

	// Create another valid hash for different password
	anotherValidPassword := "anotherPassword456"
	anotherValidHash, err := HashPassword(anotherValidPassword)
	if err != nil {
		t.Fatalf("Failed to create another valid hash: %v", err)
	}

	// Create a hash with a very long password
	longPassword := strings.Repeat("a", 10000)
	longPasswordHash, err := HashPassword(longPassword)
	if err != nil {
		t.Fatalf("Failed to create long password hash: %v", err)
	}

	tests := []struct {
		name     string
		password string
		hash     string
		wantErr  bool
	}{
		{
			name:     "both empty",
			password: "",
			hash:     "",
			wantErr:  true,
		},
		{
			name:     "valid password with malformed hash",
			password: "test",
			hash:     "malformed$hash$with$wrong$format",
			wantErr:  true,
		},
		{
			name:     "very long password with valid hash",
			password: longPassword,
			hash:     longPasswordHash, // Use the REAL hash from long password
			wantErr:  false,            // This should NOT error, just return false or true
		},
		{
			name:     "normal password with valid hash from different password",
			password: validPassword,
			hash:     anotherValidHash, // Different password's hash
			wantErr:  false,            // No error, just returns false
		},
		{
			name:     "empty password with valid hash",
			password: "",
			hash:     validHash,
			wantErr:  false, // Should not error, just return false
		},
		{
			name:     "very long wrong password with valid hash",
			password: strings.Repeat("b", 10000), // Different long password
			hash:     longPasswordHash,
			wantErr:  false, // Should not error, just return false
		},
		{
			name:     "hash with incorrect format but valid base64",
			password: "test",
			hash:     "invalid$format$but$valid$base64==",
			wantErr:  true, // Should error due to incorrect format
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := CheckPasswordHash(tt.password, tt.hash)
			if (err != nil) != tt.wantErr {
				t.Errorf("CheckPasswordHash() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func BenchmarkHashPassword(b *testing.B) {
	password := "benchmarkPassword123"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := HashPassword(password)
		if err != nil {
			b.Fatalf("HashPassword failed: %v", err)
		}
	}
}

func BenchmarkCheckPasswordHash(b *testing.B) {
	password := "benchmarkPassword123"
	hash, err := HashPassword(password)
	if err != nil {
		b.Fatalf("Failed to create hash for benchmark: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := CheckPasswordHash(password, hash)
		if err != nil {
			b.Fatalf("CheckPasswordHash failed: %v", err)
		}
	}
}
