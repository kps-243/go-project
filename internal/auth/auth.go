package auth

import (
	"crypto/rand"
	"encoding/hex"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}


func GenerateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// confirmationAlphabet exclut les caractères ambigus (0/O, 1/I) pour que
// le code reste facile à recopier à la main.
const confirmationAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"


func GenerateConfirmationCode() (string, error) {
	const length = 6
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i, c := range b {
		b[i] = confirmationAlphabet[int(c)%len(confirmationAlphabet)]
	}
	return string(b), nil
}
