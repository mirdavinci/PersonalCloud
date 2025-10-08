package domain

import "golang.org/x/crypto/bcrypt"

type User struct {
	ID             int `json:"id"`
	Username       string
	HashedPassword string
}

func (u *User) CheckPassword(password string) error {
	return bcrypt.CompareHashAndPassword([]byte(u.HashedPassword), []byte(password))
}
