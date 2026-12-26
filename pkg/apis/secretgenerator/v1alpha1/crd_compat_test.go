package v1alpha1

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestCRDsOnlyAddDocumentedPropertiesToV341(t *testing.T) {
	t.Parallel()

	const rotationProperty = "              rotationInterval:\n                type: string\n"
	const seedProperty = "              ed25519Seed:\n                maxLength: 44\n                type: string\n"
	const basicAuthEncodingEnum = "                enum:\n                  - base64\n                  - base64raw\n                  - base64url\n                  - base64rawurl\n                  - base32\n                  - base32raw\n                  - hex\n                  - raw\n"
	const stringSecretEncodingEnum = "                      enum:\n                        - base64\n                        - base64raw\n                        - base64url\n                        - base64rawurl\n                        - base32\n                        - base32raw\n                        - hex\n                        - raw\n"
	const sshPublicKeyDescFixed = "                description: 'Field in which to store SSH public key. ssh-publickey is used if not specified.'\n"
	const sshPublicKeyDescV341 = "                description: 'Field in which to store SSH private key. ssh-publickey is used if not specified.'\n"

	type replacement struct {
		from string
		to   string
	}
	tests := []struct {
		filename     string
		baseline     string
		added        []string
		replacements []replacement
	}{
		{"secretgenerator.mittwald.de_basicauths_crd.yaml", "16be3509de5a80b15c63dad80cc96e6ebf935dd16accbd499591f047f1ed8870", []string{basicAuthEncodingEnum, rotationProperty}, nil},
		{"secretgenerator.mittwald.de_sshkeypairs_crd.yaml", "6c072fead6b5151e4151afd46839410ec9cd50a870c38d861f5a52ab08a8ddd6", []string{seedProperty, rotationProperty}, []replacement{{from: sshPublicKeyDescFixed, to: sshPublicKeyDescV341}}},
		{"secretgenerator.mittwald.de_stringsecrets_crd.yaml", "58b0ec00d2802a180a39722e196aaf2accaaccbec7513b06cd2703786c2e8843", []string{stringSecretEncodingEnum, rotationProperty}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			path := filepath.Join("..", "..", "..", "..", "deploy", "crds", tt.filename)
			crd, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			withoutAdditions := crd
			for _, property := range tt.added {
				if got := bytes.Count(withoutAdditions, []byte(property)); got != 1 {
					t.Fatalf("added property count = %d, want 1", got)
				}
				withoutAdditions = bytes.Replace(withoutAdditions, []byte(property), nil, 1)
			}
			for _, rep := range tt.replacements {
				if got := bytes.Count(withoutAdditions, []byte(rep.from)); got != 1 {
					t.Fatalf("replaced snippet count = %d, want 1", got)
				}
				withoutAdditions = bytes.Replace(withoutAdditions, []byte(rep.from), []byte(rep.to), 1)
			}
			got := fmt.Sprintf("%x", sha256.Sum256(withoutAdditions))
			if got != tt.baseline {
				t.Fatalf("CRD differs from v3.4.1 beyond documented additions: got sha256 %s, want %s", got, tt.baseline)
			}
		})
	}
}
