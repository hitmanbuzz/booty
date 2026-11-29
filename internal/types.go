package internal

import "time"

type MsgUser struct {
	Id   int64
	Name string
}

// -------- HTTP BODY -------

// NOTE: will use for fetching message
type RequestConv struct {
	ConvType string `json:"conv_type"` // direct or group
	TargetId int64  `json:"target_id"` // userID or groupID depending on `ConvType`
}

// use for sending message
type RequestMsg struct {
	TargetType string `json:"target_type"`
	// either `groupID` or `userID` depending on `TargetType` to be `direct` or `group`
	TargetId int64  `json:"target_id"`
	Message  string `json:"message"`
}

type RequestCreateGroup struct {
	GroupName string `json:"group_name"`
}

type RequestJoinGroup struct {
	GroupId int64 `json:"group_id"`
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

// also use in json response
type DbMessage struct {
	Id        int64     `json:"id"`
	ConvID    int64     `json:"conv_id"`
	SenderId  int64     `json:"sender_id"`
	Data      string    `json:"data"`
	CreatedAt time.Time `json:"created_at"`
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
