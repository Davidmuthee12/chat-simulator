package chat

import "time"

type Message struct {
	Sender string    `json:"sender"`
	Text   string    `json:"text"`
	Target string    `json:"target,omitempty"`
	Room   string    `json:"room,omitempty"`
	Time   time.Time `json:"time"`
}

func NewMessage(sender, text, target, room string) Message {
	return Message{
		Sender: sender,
		Text:   text,
		Target: target,
		Room:   room,
		Time:   time.Now(),
	}
}
