package secret

import (
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/go-logr/logr"
	"github.com/spf13/viper"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestGenerateRandomStringUnpaddedCanonicalEncodings(t *testing.T) {
	t.Run("base64rawurl 32B is exact 43-char RFC 4648 canonical", func(t *testing.T) {
		for i := 0; i < 16; i++ {
			out, err := GenerateRandomString(32, EncodingBase64RawURL, true)
			if err != nil {
				t.Fatalf("GenerateRandomString() error = %v", err)
			}
			encoded := string(out)
			if len(encoded) != 43 {
				t.Fatalf("len(out) = %d, want 43", len(encoded))
			}
			if strings.Contains(encoded, "=") {
				t.Fatalf("out %q contains '=' padding", encoded)
			}
			decoded, err := base64.RawURLEncoding.Strict().DecodeString(encoded)
			if err != nil {
				t.Fatalf("RawURLEncoding.Strict().DecodeString() error = %v", err)
			}
			if len(decoded) != 32 {
				t.Fatalf("len(decoded) = %d, want 32", len(decoded))
			}
			if reencoded := base64.RawURLEncoding.EncodeToString(decoded); reencoded != encoded {
				t.Fatalf("reencoded = %q, want %q", reencoded, encoded)
			}
		}
	})

	t.Run("base64raw 32B is exact 43-char canonical standard base64", func(t *testing.T) {
		for i := 0; i < 16; i++ {
			out, err := GenerateRandomString(32, EncodingBase64Raw, true)
			if err != nil {
				t.Fatalf("GenerateRandomString() error = %v", err)
			}
			encoded := string(out)
			if len(encoded) != 43 {
				t.Fatalf("len(out) = %d, want 43", len(encoded))
			}
			if strings.Contains(encoded, "=") {
				t.Fatalf("out %q contains '=' padding", encoded)
			}
			decoded, err := base64.RawStdEncoding.Strict().DecodeString(encoded)
			if err != nil {
				t.Fatalf("RawStdEncoding.Strict().DecodeString() error = %v", err)
			}
			if len(decoded) != 32 {
				t.Fatalf("len(decoded) = %d, want 32", len(decoded))
			}
			if reencoded := base64.RawStdEncoding.EncodeToString(decoded); reencoded != encoded {
				t.Fatalf("reencoded = %q, want %q", reencoded, encoded)
			}
		}
	})

	t.Run("base32raw 32B is unpadded canonical base32", func(t *testing.T) {
		rawBase32 := base32.StdEncoding.WithPadding(base32.NoPadding)
		for i := 0; i < 16; i++ {
			out, err := GenerateRandomString(32, EncodingBase32Raw, true)
			if err != nil {
				t.Fatalf("GenerateRandomString() error = %v", err)
			}
			encoded := string(out)
			if len(encoded) != rawBase32.EncodedLen(32) {
				t.Fatalf("len(out) = %d, want %d", len(encoded), rawBase32.EncodedLen(32))
			}
			if strings.Contains(encoded, "=") {
				t.Fatalf("out %q contains '=' padding", encoded)
			}
			decoded, err := rawBase32.DecodeString(encoded)
			if err != nil {
				t.Fatalf("base32 raw DecodeString() error = %v", err)
			}
			if len(decoded) != 32 {
				t.Fatalf("len(decoded) = %d, want 32", len(decoded))
			}
			if reencoded := rawBase32.EncodeToString(decoded); reencoded != encoded {
				t.Fatalf("reencoded = %q, want %q", reencoded, encoded)
			}
		}
	})

	t.Run("character length mode trims encoded output", func(t *testing.T) {
		for _, enc := range []string{EncodingBase64, EncodingBase64Raw, EncodingBase64URL, EncodingBase64RawURL, EncodingBase32, EncodingBase32Raw, EncodingHex, EncodingRaw} {
			out, err := GenerateRandomString(24, enc, false)
			if err != nil {
				t.Fatalf("GenerateRandomString(%q) error = %v", enc, err)
			}
			if len(out) != 24 {
				t.Fatalf("encoding %q len(out) = %d, want 24", enc, len(out))
			}
		}
	})

	t.Run("hex byte length round-trips", func(t *testing.T) {
		out, err := GenerateRandomString(16, EncodingHex, true)
		if err != nil {
			t.Fatalf("GenerateRandomString(hex) error = %v", err)
		}
		if len(out) != 32 {
			t.Fatalf("len(out) = %d, want 32", len(out))
		}
		decoded, err := hex.DecodeString(string(out))
		if err != nil || len(decoded) != 16 {
			t.Fatalf("hex decode failed: len=%d err=%v", len(decoded), err)
		}
	})
}

func TestValidateEncodingAndRejectInvalidInputs(t *testing.T) {
	valid := []string{"", "base64", "base64raw", "base64url", "base64rawurl", "base32", "base32raw", "hex", "raw", " Base64RawURL "}
	for _, enc := range valid {
		if err := ValidateEncoding(enc); err != nil {
			t.Fatalf("ValidateEncoding(%q) unexpected error: %v", enc, err)
		}
	}

	invalid := []string{"base64-url", "rawbase64url", "hexadecimal", "utf8"}
	for _, enc := range invalid {
		if err := ValidateEncoding(enc); err == nil {
			t.Fatalf("ValidateEncoding(%q) = nil, want error", enc)
		}
		if _, err := GenerateRandomString(16, enc, true); err == nil {
			t.Fatalf("GenerateRandomString(16, %q, true) = nil, want error", enc)
		}
	}

	for _, badLen := range []int{0, -1, -32} {
		if _, err := GenerateRandomString(badLen, EncodingBase64, true); err == nil {
			t.Fatalf("GenerateRandomString(%d) = nil, want error", badLen)
		}
	}
}

func TestParseByteLengthRejectsNonPositiveValues(t *testing.T) {
	tests := []struct {
		name     string
		fallback int
		length   string
		wantErr  bool
	}{
		{"zero", 40, "0", true},
		{"zero bytes", 40, "0B", true},
		{"negative", 40, "-10", true},
		{"negative bytes", 40, "-10b", true},
		{"non-positive fallback with empty length", 0, "", true},
		{"whitespace trimmed", 40, " 32B ", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := ParseByteLength(tt.fallback, tt.length)
			if tt.wantErr && err == nil {
				t.Fatalf("ParseByteLength(%d, %q) = nil, want error", tt.fallback, tt.length)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("ParseByteLength(%d, %q) unexpected error: %v", tt.fallback, tt.length, err)
			}
		})
	}
}

func TestStringGeneratorRegenerateTrueAndYes(t *testing.T) {
	viper.Set("secret-length", 24)
	viper.Set("secret-encoding", EncodingBase64RawURL)
	t.Cleanup(func() {
		viper.Set("secret-length", 40)
		viper.Set("secret-encoding", EncodingBase64)
	})

	for _, regenVal := range []string{"true", "yes"} {
		t.Run("regenerate="+regenVal, func(t *testing.T) {
			instance := &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						AnnotationSecretAutoGenerate: "a,b",
						AnnotationSecretRegenerate:   regenVal,
					},
				},
				Data: map[string][]byte{
					"a": []byte("old-a"),
					"b": []byte("old-b"),
				},
			}

			gen := StringGenerator{log: logr.Discard()}
			if _, err := gen.generateData(instance); err != nil {
				t.Fatalf("generateData() error = %v", err)
			}
			if string(instance.Data["a"]) == "old-a" || string(instance.Data["b"]) == "old-b" {
				t.Fatalf("expected both keys to be regenerated for regenerate=%q", regenVal)
			}
			if _, ok := instance.Annotations[AnnotationSecretRegenerate]; ok {
				t.Fatalf("expected regenerate annotation to be removed")
			}
		})
	}
}

func TestGenerateBasicAuthDataValidation(t *testing.T) {
	t.Run("rejects password exceeding bcrypt 72 byte limit", func(t *testing.T) {
		data := map[string][]byte{}
		err := GenerateBasicAuthData(logr.Discard(), &BasicAuthConstraints{
			Username: "admin",
			Encoding: EncodingHex,
			Length:   "40B",
		}, data)
		if err == nil {
			t.Fatal("GenerateBasicAuthData() = nil, want error for >72 byte password")
		}
		if len(data) != 0 {
			t.Fatalf("data mutated on error: %v", data)
		}
	})

	t.Run("supports base64rawurl 32B", func(t *testing.T) {
		data := map[string][]byte{}
		err := GenerateBasicAuthData(logr.Discard(), &BasicAuthConstraints{
			Username: "admin",
			Encoding: EncodingBase64RawURL,
			Length:   "32B",
		}, data)
		if err != nil {
			t.Fatalf("GenerateBasicAuthData() unexpected error: %v", err)
		}
		if len(data[FieldBasicAuthPassword]) != 43 {
			t.Fatalf("password length = %d, want 43", len(data[FieldBasicAuthPassword]))
		}
	})
}
