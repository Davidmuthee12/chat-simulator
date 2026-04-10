package chat

import (
	"context"
	"fmt"
	"slices"
	"time"
)

type Room struct {
	Name     string
	Users    map[string]*User
	Messages chan Message
	Join     chan *User
	Leave    chan *User
	List     chan chan []string
}

func NewRoom(name string) *Room {
	return &Room{
		Name:     name,
		Users:    make(map[string]*User),
		Messages: make(chan Message, 64),
		Join:     make(chan *User),
		Leave:    make(chan *User),
		List:     make(chan chan []string),
	}
}

func (r *Room) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			for _, user := range r.Users {
				close(user.Inbox)
			}
			return
		case user := <-r.Join:
			r.Users[user.Name] = user
			r.broadcastSystem(fmt.Sprintf("%s joined the room", user.Name))
		case user := <-r.Leave:
			if _, ok := r.Users[user.Name]; ok {
				delete(r.Users, user.Name)
				close(user.Inbox)
				r.broadcastSystem(fmt.Sprintf("%s left the room", user.Name))
			}
		case response := <-r.List:
			users := make([]string, 0, len(r.Users))
			for name := range r.Users {
				users = append(users, name)
			}
			slices.Sort(users)
			response <- users
			close(response)
		case msg := <-r.Messages:
			r.route(msg)
		}
	}
}

func (r *Room) JoinUser(user *User) {
	r.Join <- user
}

func (r *Room) LeaveUser(user *User) {
	r.Leave <- user
}

func (r *Room) Send(msg Message) {
	r.Messages <- msg
}

func (r *Room) UsersInRoom() []string {
	response := make(chan []string, 1)
	r.List <- response
	return <-response
}

func (r *Room) route(msg Message) {
	if msg.Time.IsZero() {
		msg.Time = time.Now()
	}
	if msg.Room == "" {
		msg.Room = r.Name
	}

	if msg.Target != "" {
		if target, ok := r.Users[msg.Target]; ok {
			r.sendToUser(target, msg)
		}
		if sender, ok := r.Users[msg.Sender]; ok {
			r.sendToUser(sender, msg)
		}
		return
	}

	for _, user := range r.Users {
		if user.Name == msg.Sender {
			continue
		}
		r.sendToUser(user, msg)
	}
}

func (r *Room) broadcastSystem(text string) {
	msg := NewMessage("system", text, "", r.Name)
	for _, user := range r.Users {
		r.sendToUser(user, msg)
	}
}

func (r *Room) sendToUser(user *User, msg Message) bool {
	// Non-blocking send prevents one slow consumer from stalling the room.
	select {
	case user.Inbox <- msg:
		return true
	default:
		return false
	}
}
