package model

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// User is a person who can log in. Password holds a bcrypt hash, never the password itself.
type User struct {
	Email    string `bson:"email"`
	Password string `bson:"password" json:"-"`
	Name     string `bson:"name"`
	Admin    bool   `bson:"admin"`
}

// ErrIncorrectPassword indicates that the given password is not the password of the user.
var ErrIncorrectPassword = errors.New("incorrect password")

// SetPassword keeps the bcrypt hash of the given password.
func (u *User) SetPassword(password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hashing the password failed: %w", err)
	}

	u.Password = string(hash)

	return nil
}

// CheckPassword returns ErrIncorrectPassword when the given password does not match the hash.
func (u *User) CheckPassword(password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	if err == nil {
		return nil
	}

	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return ErrIncorrectPassword
	}

	return fmt.Errorf("checking the password failed: %w", err)
}
