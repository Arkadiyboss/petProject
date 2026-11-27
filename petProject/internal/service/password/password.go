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

func ChechHashPass(hashPass string, pass string) error {

	err := bcrypt.CompareHashAndPassword([]byte(hashPass), []byte(pass))

	if err != nil {
		return ErrPasswordValidate
	}
	return nil

}
