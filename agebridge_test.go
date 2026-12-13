package agebridge

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"filippo.io/age"
)

var plaintext = []byte("Hello World!")

func newIdentity(t *testing.T) (identity, recipient string) {
	t.Helper()
	identity, err := GenerateIdentity()
	if err != nil {
		t.Fatalf("GenerateIdentity: %v", err)
	}
	recipient, err = RecipientFromIdentity(identity)
	if err != nil {
		t.Fatalf("RecipientFromIdentity: %v", err)
	}
	return identity, recipient
}

func newLegacyIdentity(t *testing.T) (identity, recipient string) {
	t.Helper()
	generated, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatalf("GenerateX25519Identity: %v", err)
	}
	return generated.String(), generated.Recipient().String()
}

func TestGenerateIdentityIsPostQuantum(t *testing.T) {
	identity, recipient := newIdentity(t)

	if !strings.HasPrefix(identity, postQuantumIdentityPrefix) {
		t.Errorf("identity prefix = %q, want %q", identity[:20], postQuantumIdentityPrefix)
	}
	if !strings.HasPrefix(recipient, postQuantumRecipientPrefix) {
		t.Errorf("recipient prefix = %q, want %q", recipient[:10], postQuantumRecipientPrefix)
	}
	if !IsPostQuantumRecipient(recipient) {
		t.Error("IsPostQuantumRecipient(generated recipient) = false")
	}
	if IsLegacyIdentity(identity) {
		t.Error("IsLegacyIdentity(generated identity) = true")
	}
}

func TestRecipientFromLegacyIdentity(t *testing.T) {
	identity, recipient := newLegacyIdentity(t)

	got, err := RecipientFromIdentity(identity)
	if err != nil {
		t.Fatalf("RecipientFromIdentity: %v", err)
	}
	if got != recipient {
		t.Errorf("recipient = %q, want %q", got, recipient)
	}
	if !IsLegacyIdentity(identity) {
		t.Error("IsLegacyIdentity(legacy identity) = false")
	}
	if IsPostQuantumRecipient(recipient) {
		t.Error("IsPostQuantumRecipient(legacy recipient) = true")
	}
}

func TestIsValidRecipient(t *testing.T) {
	_, postQuantum := newIdentity(t)
	_, legacy := newLegacyIdentity(t)

	tests := map[string]bool{
		postQuantum:              true,
		legacy:                   true,
		"  " + postQuantum + " ": true,
		"":                       false,
		"not-a-valid-recipient":  false,
		"age1pq1abc":             false,
		"age1abc":                false,
	}
	for recipient, want := range tests {
		if got := IsValidRecipient(recipient); got != want {
			t.Errorf("IsValidRecipient(%q) = %v, want %v", recipient, got, want)
		}
	}
}

func TestRecipientFromIdentityFileContents(t *testing.T) {
	identity, recipient := newIdentity(t)
	contents := "# created: 2026-01-01T00:00:00Z\n# public key: " + recipient + "\n" + identity + "\n"

	got, err := RecipientFromIdentity(contents)
	if err != nil {
		t.Fatalf("RecipientFromIdentity: %v", err)
	}
	if got != recipient {
		t.Errorf("recipient = %q, want %q", got, recipient)
	}
}

func TestRecipientFromInvalidIdentityFails(t *testing.T) {
	if _, err := RecipientFromIdentity("not-a-valid-key"); err == nil {
		t.Fatal("RecipientFromIdentity(invalid) succeeded")
	}
}

func TestRoundTrip(t *testing.T) {
	identity, recipient := newIdentity(t)

	encrypted, err := Encrypt(plaintext, recipient)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	decrypted, err := Decrypt(encrypted, identity, 0)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if !bytes.Equal(decrypted, plaintext) {
		t.Errorf("decrypted = %q, want %q", decrypted, plaintext)
	}
}

func TestMultipleRecipientsDecryptWithEither(t *testing.T) {
	identityA, recipientA := newIdentity(t)
	identityB, recipientB := newIdentity(t)

	encrypted, err := Encrypt(plaintext, recipientA+"\n"+recipientB)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	for _, identity := range []string{identityA, identityB} {
		decrypted, err := Decrypt(encrypted, identity, 0)
		if err != nil {
			t.Fatalf("Decrypt: %v", err)
		}
		if !bytes.Equal(decrypted, plaintext) {
			t.Errorf("decrypted = %q, want %q", decrypted, plaintext)
		}
	}
}

func TestRecipientsIgnoreBlankLinesAndComments(t *testing.T) {
	identity, recipient := newIdentity(t)

	encrypted, err := Encrypt(plaintext, "# my key\n\n"+recipient+"\n")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if _, err := Decrypt(encrypted, identity, 0); err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
}

func TestDecryptWithLegacyIdentity(t *testing.T) {
	identity, recipient := newLegacyIdentity(t)

	encrypted, err := Encrypt(plaintext, recipient)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	decrypted, err := Decrypt(encrypted, identity, 0)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if !bytes.Equal(decrypted, plaintext) {
		t.Errorf("decrypted = %q, want %q", decrypted, plaintext)
	}
}

func TestDecryptTriesAllIdentities(t *testing.T) {
	legacyIdentity, legacyRecipient := newLegacyIdentity(t)
	currentIdentity, _ := newIdentity(t)

	encrypted, err := Encrypt(plaintext, legacyRecipient)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	decrypted, err := Decrypt(encrypted, currentIdentity+"\n"+legacyIdentity, 0)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if !bytes.Equal(decrypted, plaintext) {
		t.Errorf("decrypted = %q, want %q", decrypted, plaintext)
	}
}

func TestEncryptRejectsMixedRecipients(t *testing.T) {
	_, postQuantum := newIdentity(t)
	_, legacy := newLegacyIdentity(t)

	if _, err := Encrypt(plaintext, postQuantum+"\n"+legacy); err == nil {
		t.Fatal("Encrypt to mixed recipients succeeded")
	}
}

func TestEncryptRejectsBadRecipients(t *testing.T) {
	tests := map[string]string{
		"empty":     "",
		"comments":  "# nothing here\n",
		"garbage":   "not-a-valid-recipient",
		"truncated": "age1pq1abc",
	}
	for name, recipients := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Encrypt(plaintext, recipients); err == nil {
				t.Fatalf("Encrypt(%q) succeeded", recipients)
			}
		})
	}
}

func TestDecryptWithWrongIdentityReportsNoMatch(t *testing.T) {
	_, recipient := newIdentity(t)
	other, _ := newIdentity(t)

	encrypted, err := Encrypt(plaintext, recipient)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	_, err = Decrypt(encrypted, other, 0)
	if err == nil || err.Error() != ErrNoIdentityMatch {
		t.Fatalf("Decrypt error = %v, want %q", err, ErrNoIdentityMatch)
	}
}

func TestDecryptGarbageFails(t *testing.T) {
	identity, _ := newIdentity(t)

	if _, err := Decrypt([]byte("this is not age ciphertext"), identity, 0); err == nil {
		t.Fatal("Decrypt(garbage) succeeded")
	}
}

func TestDecryptWithoutIdentitiesFails(t *testing.T) {
	_, recipient := newIdentity(t)
	encrypted, err := Encrypt(plaintext, recipient)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if _, err := Decrypt(encrypted, "", 0); err == nil || err.Error() != ErrNoIdentities {
		t.Fatalf("Decrypt error = %v, want %q", err, ErrNoIdentities)
	}
}

func TestDecryptEnforcesSizeLimit(t *testing.T) {
	identity, recipient := newIdentity(t)
	encrypted, err := Encrypt(plaintext, recipient)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	if _, err := Decrypt(encrypted, identity, int64(len(plaintext))); err != nil {
		t.Fatalf("Decrypt at the limit: %v", err)
	}
	_, err = Decrypt(encrypted, identity, int64(len(plaintext))-1)
	if err == nil || err.Error() != ErrTooLarge {
		t.Fatalf("Decrypt error = %v, want %q", err, ErrTooLarge)
	}
}

func TestRoundTripLargePayload(t *testing.T) {
	identity, recipient := newIdentity(t)
	payload := bytes.Repeat([]byte("0123456789abcdef"), 1<<16)

	encrypted, err := Encrypt(payload, recipient)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	decrypted, err := Decrypt(encrypted, identity, int64(len(payload)))
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if !bytes.Equal(decrypted, payload) {
		t.Error("decrypted payload differs from the original")
	}
}

func requireCLI(t *testing.T) {
	t.Helper()
	for _, name := range []string{"age", "age-keygen"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skipf("%s is not installed", name)
		}
	}
}

func cliIdentity(t *testing.T, dir string, postQuantum bool) (identityPath, identity, recipient string) {
	t.Helper()
	identityPath = filepath.Join(dir, "identity.txt")
	args := []string{"-o", identityPath}
	if postQuantum {
		args = append([]string{"-pq"}, args...)
	}
	if out, err := exec.Command("age-keygen", args...).CombinedOutput(); err != nil {
		t.Fatalf("age-keygen: %v\n%s", err, out)
	}

	contents, err := os.ReadFile(identityPath)
	if err != nil {
		t.Fatalf("read identity: %v", err)
	}
	for _, line := range strings.Split(string(contents), "\n") {
		switch {
		case strings.HasPrefix(line, "# public key: "):
			recipient = strings.TrimPrefix(line, "# public key: ")
		case strings.HasPrefix(line, "AGE-SECRET-KEY-"):
			identity = line
		}
	}
	if identity == "" {
		t.Fatalf("no identity in %s", identityPath)
	}
	if recipient == "" {
		out, err := exec.Command("age-keygen", "-y", identityPath).Output()
		if err != nil {
			t.Fatalf("age-keygen -y: %v", err)
		}
		recipient = strings.TrimSpace(string(out))
	}
	return identityPath, identity, recipient
}

func TestInteropBridgeDecryptsCLIOutput(t *testing.T) {
	requireCLI(t)

	for name, postQuantum := range map[string]bool{"post-quantum": true, "x25519": false} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			_, identity, recipient := cliIdentity(t, dir, postQuantum)

			cmd := exec.Command("age", "-r", recipient)
			cmd.Stdin = bytes.NewReader(plaintext)
			encrypted, err := cmd.Output()
			if err != nil {
				t.Fatalf("age encrypt: %v", err)
			}

			decrypted, err := Decrypt(encrypted, identity, 0)
			if err != nil {
				t.Fatalf("Decrypt: %v", err)
			}
			if !bytes.Equal(decrypted, plaintext) {
				t.Errorf("decrypted = %q, want %q", decrypted, plaintext)
			}
		})
	}
}

func TestInteropCLIDecryptsBridgeOutput(t *testing.T) {
	requireCLI(t)

	dir := t.TempDir()
	identityPath, _, recipient := cliIdentity(t, dir, true)

	encrypted, err := Encrypt(plaintext, recipient)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	cmd := exec.Command("age", "-d", "-i", identityPath)
	cmd.Stdin = bytes.NewReader(encrypted)
	decrypted, err := cmd.Output()
	if err != nil {
		t.Fatalf("age decrypt: %v", err)
	}
	if !bytes.Equal(decrypted, plaintext) {
		t.Errorf("decrypted = %q, want %q", decrypted, plaintext)
	}
}

func TestInteropBridgeIdentityWorksWithCLI(t *testing.T) {
	requireCLI(t)

	identity, recipient := newIdentity(t)
	dir := t.TempDir()
	identityPath := filepath.Join(dir, "identity.txt")
	if err := os.WriteFile(identityPath, []byte(identity+"\n"), 0o600); err != nil {
		t.Fatalf("write identity: %v", err)
	}

	out, err := exec.Command("age-keygen", "-y", identityPath).Output()
	if err != nil {
		t.Fatalf("age-keygen -y: %v", err)
	}
	if got := strings.TrimSpace(string(out)); got != recipient {
		t.Errorf("CLI recipient = %q, bridge recipient = %q", got, recipient)
	}
}
