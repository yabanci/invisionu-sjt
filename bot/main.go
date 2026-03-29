package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
	"github.com/invisionu/sjt-bot/internal/client"
	"github.com/invisionu/sjt-bot/internal/handler"
	"github.com/invisionu/sjt-bot/internal/state"
	"github.com/redis/go-redis/v9"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file")
	}

	token := os.Getenv("TELEGRAM_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_TOKEN is required")
	}

	apiURL := os.Getenv("API_URL")
	if apiURL == "" {
		apiURL = "http://localhost:8080"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}

	// Redis
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("redis url: %v", err)
	}
	rdb := redis.NewClient(opts)
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis ping: %v", err)
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatalf("bot: %v", err)
	}
	bot.Debug = os.Getenv("BOT_DEBUG") == "true"
	log.Printf("bot: authorized as @%s", bot.Self.UserName)

	stateStore := state.NewStore(rdb)
	apiClient := client.New(apiURL)
	h := handler.New(bot, apiClient, stateStore)

	// Graceful shutdown
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGTERM, syscall.SIGINT)

	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 60
	updates := bot.GetUpdatesChan(updateConfig)

	log.Println("bot: listening for updates...")

	for {
		select {
		case <-done:
			log.Println("bot: shutting down")
			bot.StopReceivingUpdates()
			return
		case update := <-updates:
			go h.HandleUpdate(ctx, update)
		}
	}
}
