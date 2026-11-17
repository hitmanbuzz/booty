package internal

import "time"

// `user` table column structure
type DbUser struct {
	Id   int64
	Name string
	// hash password
	Password  string
	CreatedAt time.Time
}
