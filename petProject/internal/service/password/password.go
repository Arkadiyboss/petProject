package password

import (
	"golang.org/x/crypto/bcrypt"
)

func EncryptPass(pass string) (string, error) {

	hashPass, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)

	if err != nil {
		return "", err
	}

	return string(hashPass), nil
}

func ValidateHash(first string, second string) error {

	err := bcrypt.CompareHashAndPassword([]byte(first), []byte(second))

	if err != nil {
		return errPasswordValidate
	}
	return nil

}
