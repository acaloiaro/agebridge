package agebridge

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"filippo.io/age"
)

const (
	ErrNoIdentityMatch = "no identity matched any of the recipients"
	ErrTooLarge        = "decrypted data exceeds the size limit"
	ErrNoRecipients    = "no recipients"
	ErrNoIdentities    = "no identities"
)

const (
	postQuantumRecipientPrefix = "age1pq1"
	classicRecipientPrefix     = "age1"
	postQuantumIdentityPrefix  = "AGE-SECRET-KEY-PQ-1"
	classicIdentityPrefix      = "AGE-SECRET-KEY-1"
)

func GenerateIdentity() (string, error) {
	identity, err := age.GenerateHybridIdentity()
	if err != nil {
		return "", err
	}
	return identity.String(), nil
}

func RecipientFromIdentity(identity string) (string, error) {
	lines := nonEmptyLines(identity)
	if len(lines) == 0 {
		return "", errors.New(ErrNoIdentities)
	}
	parsed, err := parseIdentity(lines[0])
	if err != nil {
		return "", err
	}
	switch id := parsed.(type) {
	case *age.HybridIdentity:
		return id.Recipient().String(), nil
	case *age.X25519Identity:
		return id.Recipient().String(), nil
	}
	return "", fmt.Errorf("unsupported identity type %T", parsed)
}

func IsPostQuantumRecipient(recipient string) bool {
	_, err := age.ParseHybridRecipient(strings.TrimSpace(recipient))
	return err == nil
}

func IsValidRecipient(recipient string) bool {
	_, err := parseRecipient(strings.TrimSpace(recipient))
	return err == nil
}

func IsLegacyIdentity(identity string) bool {
	_, err := age.ParseX25519Identity(strings.TrimSpace(identity))
	return err == nil
}

func Encrypt(plain []byte, recipients string) ([]byte, error) {
	parsed, err := parseRecipients(recipients)
	if err != nil {
		return nil, err
	}

	var out bytes.Buffer
	writer, err := age.Encrypt(&out, parsed...)
	if err != nil {
		return nil, err
	}
	if _, err := writer.Write(plain); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func Decrypt(ciphertext []byte, identities string, maxSize int64) ([]byte, error) {
	parsed, err := parseIdentities(identities)
	if err != nil {
		return nil, err
	}

	reader, err := age.Decrypt(bytes.NewReader(ciphertext), parsed...)
	if err != nil {
		var noMatch *age.NoIdentityMatchError
		if errors.As(err, &noMatch) {
			return nil, errors.New(ErrNoIdentityMatch)
		}
		return nil, err
	}

	if maxSize <= 0 {
		return io.ReadAll(reader)
	}

	plain, err := io.ReadAll(io.LimitReader(reader, maxSize+1))
	if err != nil {
		return nil, err
	}
	if int64(len(plain)) > maxSize {
		return nil, errors.New(ErrTooLarge)
	}
	return plain, nil
}

func parseRecipients(recipients string) ([]age.Recipient, error) {
	var parsed []age.Recipient
	for _, line := range nonEmptyLines(recipients) {
		recipient, err := parseRecipient(line)
		if err != nil {
			return nil, err
		}
		parsed = append(parsed, recipient)
	}
	if len(parsed) == 0 {
		return nil, errors.New(ErrNoRecipients)
	}
	return parsed, nil
}

func parseRecipient(recipient string) (age.Recipient, error) {
	switch lower := strings.ToLower(recipient); {
	case strings.HasPrefix(lower, postQuantumRecipientPrefix):
		return age.ParseHybridRecipient(recipient)
	case strings.HasPrefix(lower, classicRecipientPrefix):
		return age.ParseX25519Recipient(recipient)
	}
	return nil, fmt.Errorf("unknown recipient type %q", recipient)
}

func parseIdentities(identities string) ([]age.Identity, error) {
	var parsed []age.Identity
	for _, line := range nonEmptyLines(identities) {
		identity, err := parseIdentity(line)
		if err != nil {
			return nil, err
		}
		parsed = append(parsed, identity)
	}
	if len(parsed) == 0 {
		return nil, errors.New(ErrNoIdentities)
	}
	return parsed, nil
}

func parseIdentity(identity string) (age.Identity, error) {
	identity = strings.TrimSpace(identity)
	switch upper := strings.ToUpper(identity); {
	case strings.HasPrefix(upper, postQuantumIdentityPrefix):
		return age.ParseHybridIdentity(identity)
	case strings.HasPrefix(upper, classicIdentityPrefix):
		return age.ParseX25519Identity(identity)
	}
	return nil, errors.New("unknown identity type")
}

func nonEmptyLines(s string) []string {
	var lines []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}
