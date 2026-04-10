package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Davidmuthee12/chat-simulator/internals/chat"
	"github.com/Davidmuthee12/chat-simulator/internals/server"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	rooms := map[string]*chat.Room{
		"general":     chat.NewRoom("general"),
		"gaming":      chat.NewRoom("gaming"),
		"programming": chat.NewRoom("programming"),
	}

	for _, room := range rooms {
		go room.Run(ctx)
	}

	startTerminalSimulation(ctx, rooms["general"])

	mux := http.NewServeMux()
	chatServer := server.NewChatServer(ctx, rooms)
	chatServer.RegisterRoutes(mux)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	fmt.Println("Chat simulator running on http://localhost:8080")
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}

func startTerminalSimulation(ctx context.Context, room *chat.Room) {
	profiles := map[string][2]int{
		"Alice":   {1, 2},
		"Bob":     {2, 4},
		"Charlie": {1, 3},
		"Eve":     {3, 5},
	}

	phrases := []string{
		"Hello everyone!",
		"Anyone learning Go concurrency?",
		"Channels feel powerful once they click.",
		"I am testing random delays now.",
		"Fan-in and fan-out patterns are neat.",
	}

	users := make([]*chat.User, 0, len(profiles))
	for name := range profiles {
		user := chat.NewUser(name)
		users = append(users, user)
		room.JoinUser(user)
		go user.Listen(ctx)
	}

	for _, user := range users {
		go func(u *chat.User) {
			rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(len(u.Name))))
			minDelay := profiles[u.Name][0]
			maxDelay := profiles[u.Name][1]

			for {
				select {
				case <-ctx.Done():
					return
				default:
				}

				delay := time.Duration(rng.Intn(maxDelay-minDelay+1)+minDelay) * time.Second
				time.Sleep(delay)

				text := phrases[rng.Intn(len(phrases))]
				target := ""

				if rng.Intn(100) < 25 {
					candidate := users[rng.Intn(len(users))]
					if candidate.Name != u.Name {
						target = candidate.Name
						text = fmt.Sprintf("(private) %s", strings.ToLower(text))
					}
				}

				room.Send(chat.NewMessage(u.Name, text, target, room.Name))
			}
		}(user)
	}
}
