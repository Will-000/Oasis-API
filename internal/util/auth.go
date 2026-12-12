package util

import (
	"golang.org/x/crypto/bcrypt"
)

const (
	argonMemory     = 64 * 1024
	argonIterations = 3
	argonThreads    = 4
	argonKeyLen     = 32
	saltLen         = 16
)

func GeneratePassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func VerifyPassword(hashedPassword string, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err != nil
}
