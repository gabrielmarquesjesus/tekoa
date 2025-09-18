package person

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
)

func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	_, err := rand.Read(salt)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	h.Write(salt)
	h.Write([]byte(password))
	hash := h.Sum(nil)
	return base64.StdEncoding.EncodeToString(salt) + ":" + base64.StdEncoding.EncodeToString(hash), nil
}

func VerifyPassword(stored, password string) (bool, error) {
	parts := [2]string{}
	sep := -1
	for i, c := range stored {
		if c == ':' {
			sep = i
			break
		}
	}
	if sep == -1 {
		return false, errors.New("invalid stored password format")
	}
	parts[0] = stored[:sep]
	parts[1] = stored[sep+1:]
	salt, err := base64.StdEncoding.DecodeString(parts[0])
	if err != nil {
		return false, err
	}
	hash, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return false, err
	}
	h := sha256.New()
	h.Write(salt)
	h.Write([]byte(password))
	check := h.Sum(nil)
	return string(check) == string(hash), nil
}
