package common

import (
	"golang.org/x/crypto/bcrypt"
)

// must be created via NewPassword
type Password string

func NewPassword(v string) (Password, error) {
	// if len(v) < 8 || len(v) > 72 {
	// 	return "", fmt.Errorf("invalid password")
	// }
	return Password(v), nil
}

func (p Password) Encrypt() (Password, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return Password(hashed), nil
}

func (p Password) String() string {
	return string(p)
}
