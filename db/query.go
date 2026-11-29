package db

import (
	"booty/internal"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// `password` is hash
//
// returns (`userID`, `error`)
func (d *DatabaseHandler) InsertUser(pctx context.Context, username, password string) (int64, error) {
	ctx, cancel := context.WithTimeout(pctx, 3*time.Second)
	defer cancel()

	query := `
		INSERT INTO users (name, password_hash)
		VALUES ($1, $2)
		ON CONFLICT (name) DO NOTHING
		RETURNING id
	`

	var userID int64
	err := d.pool.QueryRow(ctx, query, username, password).Scan(&userID)
	return userID, err
}

// returns (`groupID`, `error`)
func (d *DatabaseHandler) InsertGroup(pctx context.Context, creatorID int64, groupName string) (int64, error) {
	ctx, cancel := context.WithTimeout(pctx, 5*time.Second)
	defer cancel()

	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return -1, err
	}

	defer tx.Rollback(ctx)

	query := `
		INSERT INTO conversations (type, name, creator_id)
		VALUES ('group', $1, $2)
		ON CONFLICT (name) WHERE type = 'group'
		DO NOTHING
		RETURNING id
	`

	var groupID int64
	err = tx.QueryRow(ctx, query, groupName, creatorID).Scan(&groupID)

	if errors.Is(err, pgx.ErrNoRows) {
		return -1, fmt.Errorf("group with that name already exist")
	}

	if err != nil {
		return -1, err
	}

	query = `
		INSERT INTO conversation_members (conversation_id, user_id, role)
		VALUES ($1, $2, 'owner')
	`
	_, err = tx.Exec(ctx, query, groupID, creatorID)
	if err != nil {
		return -1, err
	}

	err = tx.Commit(ctx)
	if err != nil {
		return -1, err
	}

	return groupID, nil
}

// returns (`groupName`, `joinedAt`, `error`)
func (d *DatabaseHandler) InsertUserToGroup(pctx context.Context, userID int64, groupID int64) (string, time.Time, error) {
	ctx, cancel := context.WithTimeout(pctx, 3*time.Second)
	defer cancel()

	query := `
		INSERT INTO conversation_members (conversation_id, user_id, role)
		VALUES ($1, $2, 'member')
		ON CONFLICT (conversation_id, user_id) DO NOTHING
		RETURNING joined_at
	`

	var joinedAt time.Time
	err := d.pool.QueryRow(ctx, query, groupID, userID).Scan(&joinedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", time.Time{}, fmt.Errorf("user already in group")
	}

	if err != nil {
		return "", time.Time{}, err
	}

	query = `
		SELECT name FROM conversations
		WHERE id = $1 AND type = 'group'
	`

	var groupName string
	err = d.pool.QueryRow(ctx, query, groupID).Scan(&groupName)
	if err != nil {
		return "", time.Time{}, err
	}

	return groupName, joinedAt.UTC(), nil
}

func (d *DatabaseHandler) GetConvIdByUser(pctx context.Context, userID int64, convIds chan<- int64) error {
	ctx, cancel := context.WithTimeout(pctx, 5*time.Second)
	defer cancel()

	query := `
		SELECT conversation_id FROM conversation_members
		WHERE user_id = $1
	`

	rows, err := d.pool.Query(ctx, query, userID)
	if err != nil {
		return err
	}

	defer rows.Close()
	defer close(convIds)

	for rows.Next() {
		var convID int64
		err := rows.Scan(&convID)
		if err != nil {
			return err
		}

		convIds <- convID
	}

	if err := rows.Err(); err != nil {
		return err
	}

	return nil
}

// returns (`convIds` `error`)
//
// get all the ids from `conversation` table
func (d *DatabaseHandler) GetAllConvIds(pctx context.Context, convIds chan<- int64) error {
	ctx, cancel := context.WithTimeout(pctx, 10*time.Second)
	defer cancel()

	query := `SELECT id FROM conversations`

	rows, err := d.pool.Query(ctx, query)
	if err != nil {
		return err
	}

	defer rows.Close()
	defer close(convIds)

	for rows.Next() {
		var convID int64
		err := rows.Scan(&convID)
		if err != nil {
			return err
		}

		convIds <- convID
	}

	if err := rows.Err(); err != nil {
		return err
	}

	return nil
}

// returns (`convID`, `error`)
//
// will create a new dm if not exist
//
// `user1ID` is the one who is querying the database
func (d *DatabaseHandler) CreateDirectMessage(pctx context.Context, user1ID, user2ID int64) (int64, error) {
	ctx, cancel := context.WithTimeout(pctx, 10*time.Second)
	defer cancel()

	u1, u2 := user1ID, user2ID
	if u1 > u2 {
		u1, u2 = u2, u1
	}

	// create if no existing direct message between the 2 users
	query := `
		INSERT INTO conversations (type, direct_user1, direct_user2)
		VALUES ('direct', $1, $2)
		ON CONFLICT (direct_user1, direct_user2) WHERE type = 'direct'
		DO NOTHING
		RETURNING id
	`

	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return -1, err
	}

	defer tx.Rollback(ctx)

	var dmID int64
	err = tx.QueryRow(ctx, query, u1, u2).Scan(&dmID)

	// fetch existing direct message id
	if errors.Is(err, pgx.ErrNoRows) {
		query = `
			SELECT id FROM conversations
			WHERE type = 'direct' AND direct_user1 = $1 AND direct_user2 = $2
		`
		err = tx.QueryRow(ctx, query, u1, u2).Scan(&dmID)
		if err != nil {
			return -1, err
		}
	}

	if err != nil {
		return -1, err
	}

	query = `
		INSERT INTO conversation_members (conversation_id, user_id)
		VALUES ($1, $2)
	`

	batch := &pgx.Batch{}
	batch.Queue(query, dmID, user1ID)
	batch.Queue(query, dmID, user2ID)

	br := tx.SendBatch(ctx, batch)
	defer br.Close()

	for i := 0; i < batch.Len(); i++ {
		_, err := br.Exec()
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgErr.Code == "23505" {
				return dmID, nil
			} else {
				return -1, err
			}
		}

		if err != nil {
			return -1, err
		}
	}

	if err := br.Close(); err != nil {
		return -1, err
	}

	d.logger.Info("user insert to conversation_member", "userID", user1ID, "convID", dmID)
	d.logger.Info("user insert to conversation_member", "userID", user2ID, "convID", dmID)

	err = tx.Commit(ctx)
	if err != nil {
		return -1, err
	}

	// also known as `convID`
	return dmID, nil
}

func (d *DatabaseHandler) GetUserByName(pctx context.Context, name string) (internal.DbUser, error) {
	ctx, cancel := context.WithTimeout(pctx, 3*time.Second)
	defer cancel()

	query := `
		SELECT * FROM users
		WHERE name = $1
	`

	var user internal.DbUser
	err := d.pool.QueryRow(ctx, query, name).Scan(
		&user.UserId,
		&user.Name,
		&user.Password,
		&user.CreatedAt,
	)

	return user, err
}

func (d *DatabaseHandler) UserExist(pctx context.Context, userID int64) (bool, error) {
	ctx, cancel := context.WithTimeout(pctx, 3*time.Second)
	defer cancel()

	query := `
		SELECT EXISTS (
			SELECT 1 FROM users WHERE id = $1
		)
	`

	var exist bool
	err := d.pool.QueryRow(ctx, query, userID).Scan(&exist)
	if err != nil {
		return false, err
	}

	return exist, nil
}

func (d *DatabaseHandler) GroupExist(pctx context.Context, groupID int64) (bool, error) {
	ctx, cancel := context.WithTimeout(pctx, 3*time.Second)
	defer cancel()

	query := `
		SELECT EXISTS (
			SELECT 1 FROM conversations
			WHERE id = $1 AND type = 'group'
		)
	`

	var exist bool
	err := d.pool.QueryRow(ctx, query, groupID).Scan(&exist)
	if err != nil {
		return false, err
	}

	return exist, nil
}

// return (`message id`, `createdAt`, `error`)
//
// `convID` can be either `groupID` or `dmID` depending on where the message is send
func (d *DatabaseHandler) InsertMessage(pctx context.Context, convID int64, senderID int64, message string) (int64, time.Time, error) {
	ctx, cancel := context.WithTimeout(pctx, 3*time.Second)
	defer cancel()

	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return -1, time.Time{}, err
	}

	defer tx.Rollback(ctx)

	var ok bool
	query := `
		SELECT EXISTS (
			SELECT 1 FROM conversation_members
			WHERE conversation_id = $1 AND user_id = $2
		)
	`

	err = tx.QueryRow(ctx, query, convID, senderID).Scan(&ok)
	if err != nil {
		return -1, time.Time{}, err
	}

	if !ok {
		return -1, time.Time{}, fmt.Errorf("user is not a member, convID: %d, senderID: %d", convID, senderID)
	}

	query = `
		INSERT INTO messages (conversation_id, sender_id, data)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	var messageID int64
	var createdAt time.Time
	err = tx.QueryRow(ctx, query, convID, senderID, message).Scan(&messageID, &createdAt)

	err = tx.Commit(ctx)
	if err != nil {
		return -1, time.Time{}, err
	}

	return messageID, createdAt, nil
}

// `cursorID` is use for getting old messages by using the last message id fetch
//
// fetch message from newest to oldest (descending)
func (d *DatabaseHandler) FetchMessages(pctx context.Context, convID int64, limit int, cursorID *int64) ([]internal.DbMessage, error) {
	if cursorID == nil {
		d.logger.Info("fetching message without cursorID")
	} else {
		d.logger.Info("fetching message with cursorID")
	}

	ctx, cancel := context.WithTimeout(pctx, 5*time.Second)
	defer cancel()

	var query string
	var args []any

	if cursorID == nil {
		query = `
			SELECT id, conversation_id, sender_id, data, created_at
			FROM messages
			WHERE conversation_id = $1
			ORDER BY id DESC
			LIMIT $2
		`
		args = []any{convID, limit}
	} else {
		query = `
			SELECT id, conversation_id, sender_id, data, created_at
			FROM messages
			WHERE conversation_id = $1 
			  AND id < $2
			ORDER BY id DESC
			LIMIT $3
		`
		args = []any{convID, *cursorID, limit}
	}

	rows, err := d.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var messages []internal.DbMessage
	for rows.Next() {
		var msg internal.DbMessage
		err := rows.Scan(&msg.Id, &msg.ConvID, &msg.SenderId, &msg.Data, &msg.CreatedAt)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	d.logger.Info("message fetch from db",
		"convID", convID,
		"limit", limit,
		"cursorID", cursorID,
		"total_messages", len(messages),
	)
	return messages, nil
}
