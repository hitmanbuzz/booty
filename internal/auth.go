package internal

import "golang.org/x/crypto/bcrypt"

// `bcrypt` hashing
func HashPass(pass string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	return string(bytes), err
}

// compare password using `bcrypt` internal compare hash password
func ComparePass(pass, hashpass string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashpass), []byte(pass))
	if err == nil {
		return true
	}
	return false
}
