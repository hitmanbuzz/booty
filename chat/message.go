package chat

import "os"

type Message interface {
	message()
}

type MessageText struct {
	Data []byte
}

func (mt MessageText) message() {}

type MessageFile struct {
	Metadata os.FileInfo
	Data     []byte
}

func (mt MessageFile) message() {}
