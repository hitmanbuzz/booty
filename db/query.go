package db

import (
	"booty/internal"
	"context"
	"time"
)

// `password` is hash
//
// return `userID` and error
func (d *DatabaseHandler) InsertUser(pctx context.Context, username, password string) (int64, error) {
	ctx, cancel := context.WithTimeout(pctx, 3*time.Second)
	defer cancel()

	query := `
		INSERT INTO users (name, password)
		VALUES ($1, $2)
		ON CONFLICT (name) DO NOTHING
		RETURNING id
	`

	var userID int64 = -1
	err := d.pool.QueryRow(ctx, query, username, password).Scan(&userID)
	return userID, err
}

// return `password` and error
//
// `password` is the hash version stored in the database
func (d *DatabaseHandler) GetUser(pctx context.Context, username string) (internal.DbUser, error) {
	ctx, cancel := context.WithTimeout(pctx, 3*time.Second)
	defer cancel()

	query := `
		SELECT * FROM users
		WHERE name = $1
	`

	var user internal.DbUser
	err := d.pool.QueryRow(ctx, query, username).Scan(
		&user.Id,
		&user.Name,
		&user.Password,
		&user.CreatedAt,
	)

	return user, err
}

// return `message id` and error
func (d *DatabaseHandler) InsertMessage(pctx context.Context, userID int64, message string) (int64, error) {
	ctx, cancel := context.WithTimeout(pctx, 3*time.Second)
	defer cancel()

	query := `
		INSERT INTO messages (user_id, data)
		VALUES ($1, $2)
		RETURNING id
	`

	var messageID int64
	err := d.pool.QueryRow(ctx, query, userID, message).Scan(&messageID)
	return messageID, err
}
