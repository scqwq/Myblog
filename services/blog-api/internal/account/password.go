package account

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const passwordPrefix = "$argon2id$v=19$m=19456,t=2,p=1$"

func validPassword(password string) bool {
	return len(password) <= 256 && utf8.ValidString(password) && utf8.RuneCountInString(password) >= 8
}

func passwordKey(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32)
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	return passwordPrefix + base64.RawStdEncoding.EncodeToString(salt) + "$" +
		base64.RawStdEncoding.EncodeToString(passwordKey(password, salt)), nil
}

func checkPassword(password, encoded string) bool {
	salt := make([]byte, 16)
	expected := make([]byte, 32)
	valid := false
	if payload, ok := strings.CutPrefix(encoded, passwordPrefix); ok {
		saltText, keyText, found := strings.Cut(payload, "$")
		decodedSalt, errSalt := base64.RawStdEncoding.DecodeString(saltText)
		decodedKey, errKey := base64.RawStdEncoding.DecodeString(keyText)
		if found && errSalt == nil && errKey == nil && len(decodedSalt) == len(salt) && len(decodedKey) == len(expected) {
			salt, expected, valid = decodedSalt, decodedKey, true
		}
	}
	match := subtle.ConstantTimeCompare(passwordKey(password, salt), expected) == 1
	return valid && match
}
