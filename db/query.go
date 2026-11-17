package db

import (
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
