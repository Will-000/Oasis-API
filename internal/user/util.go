package user

import "golang.org/x/crypto/bcrypt"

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

func IsValidPermission(permission string) bool {
	switch Permissions(permission) {
	case None, View, Edit, Owner:
		return true
	}
	return false
}
