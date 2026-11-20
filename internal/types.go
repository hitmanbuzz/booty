package internal

import "time"

type MsgUser struct {
	Id   int64
	Name string
}

// -------- HTTP BODY -------

type RequestConv struct {
	ConvType string `json:"conv_type"` // direct or group
	TargetId int64  `json:"target_id"` // userID or groupID depending on `ConvType`
}

type RequestMsg struct {
	TargetType string `json:"target_type"`
	// either `groupID` or `userID` depending on `TargetType` to be `direct` or `group`
	TargetId int64  `json:"target_id"`
	Message  string `json:"message"`
}

// ------- DATABASE ------

// `user` table column structure (database)
type DbUser struct {
	UserId int64
	Name   string
	// hash password
	Password  string
	CreatedAt time.Time
}

// ------- REDIS -------

// use in redis for storing online user (hash object)
type RedisUser struct {
	UserId int64  `redis:"user_id"`
	Name   string `redis:"name"`
}

type RedisConv struct {
	ConvId int64
	UserId int64
}
