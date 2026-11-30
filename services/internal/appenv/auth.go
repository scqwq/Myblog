package appenv

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
)

func AuthSecret() ([]byte, error) {
	value := os.Getenv("BLOG_AUTH_SECRET")
	if value == "" {
		return nil, nil
	}
	secret, err := base64.StdEncoding.DecodeString(value)
	if err != nil || len(secret) < 32 {
		return nil, errors.New("BLOG_AUTH_SECRET must be a base64 value containing at least 32 random bytes")
	}
	return secret, nil
}

func CommentWriteKey(secret []byte) string {
	if len(secret) == 0 {
		return ""
	}
	digest := hmac.New(sha256.New, secret)
	digest.Write([]byte("myblog-comment-rpc-v1"))
	return hex.EncodeToString(digest.Sum(nil))
}
