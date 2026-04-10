package chat

import (
	"context"
	"fmt"
	"time"
)

type User struct {
	Name  string
	Inbox chan Message
}

func NewUser(name string) *User {
	return &User{
		Name:  name,
		Inbox: make(chan Message, 32),
	}
}

func (u *User) Listen(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-u.Inbox:
			if !ok {
				return
			}

			if msg.Target != "" && msg.Target != u.Name {
				continue
			}

			fmt.Printf("[%s][%s -> %s]: %s\n", msg.Time.Format("15:04:05"), msg.Sender, u.Name, msg.Text)
		}
	}
}

func (u *User) Send(room chan<- Message, text, target, roomName string) {
	room <- Message{
		Sender: u.Name,
		Text:   text,
		Target: target,
		Room:   roomName,
		Time:   time.Now(),
	}
}
