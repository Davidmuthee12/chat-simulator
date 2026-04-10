package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Davidmuthee12/chat-simulator/internals/chat"
	"github.com/gorilla/websocket"
)

type ChatServer struct {
	rooms    map[string]*chat.Room
	guestID  atomic.Uint64
	upgrader websocket.Upgrader
	ctx      context.Context
}

type incomingMessage struct {
	Text   string `json:"text"`
	Target string `json:"target,omitempty"`
}

func NewChatServer(ctx context.Context, rooms map[string]*chat.Room) *ChatServer {
	return &ChatServer{
		rooms: rooms,
		ctx:   ctx,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(_ *http.Request) bool { return true },
		},
	}
}

func (s *ChatServer) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("/", http.FileServer(http.Dir("web")))
	mux.HandleFunc("/ws", s.handleWebSocket)
	mux.HandleFunc("/api/rooms", s.handleRooms)
}

func (s *ChatServer) handleRooms(w http.ResponseWriter, _ *http.Request) {
	rooms := make([]string, 0, len(s.rooms))
	for name := range s.rooms {
		rooms = append(rooms, name)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"rooms": rooms})
}

func (s *ChatServer) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	roomName := strings.TrimSpace(r.URL.Query().Get("room"))
	if roomName == "" {
		roomName = "general"
	}

	room, ok := s.rooms[roomName]
	if !ok {
		_ = conn.WriteJSON(chat.NewMessage("system", fmt.Sprintf("room '%s' does not exist", roomName), "", roomName))
		_ = conn.Close()
		return
	}

	name := strings.TrimSpace(r.URL.Query().Get("name"))
	if name == "" {
		name = fmt.Sprintf("Guest-%d", s.guestID.Add(1))
	}

	user := chat.NewUser(name)
	room.JoinUser(user)

	defer func() {
		room.LeaveUser(user)
		_ = conn.Close()
	}()

	writeDone := make(chan struct{})
	go func() {
		defer close(writeDone)
		for {
			select {
			case <-s.ctx.Done():
				return
			case msg, ok := <-user.Inbox:
				if !ok {
					return
				}
				_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err := conn.WriteJSON(msg); err != nil {
					return
				}
			}
		}
	}()

	for {
		_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		_, data, err := conn.ReadMessage()
		if err != nil {
			<-writeDone
			return
		}

		var payload incomingMessage
		if err := json.Unmarshal(data, &payload); err != nil {
			payload.Text = strings.TrimSpace(string(data))
		}

		payload.Text = strings.TrimSpace(payload.Text)
		payload.Target = strings.TrimSpace(payload.Target)
		if payload.Text == "" {
			continue
		}

		if strings.HasPrefix(payload.Text, "/private ") {
			parts := strings.SplitN(strings.TrimPrefix(payload.Text, "/private "), " ", 2)
			if len(parts) == 2 {
				payload.Target = strings.TrimSpace(parts[0])
				payload.Text = strings.TrimSpace(parts[1])
			}
		}

		if strings.EqualFold(payload.Text, "/users") {
			users := room.UsersInRoom()
			room.Send(chat.NewMessage("system", "connected users: "+strings.Join(users, ", "), user.Name, roomName))
			continue
		}

		room.Send(chat.NewMessage(user.Name, payload.Text, payload.Target, roomName))
	}
}
