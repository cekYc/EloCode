package main

import (
	"log"
	"time"

	"github.com/elocode/backend/internal/api"
	"github.com/elocode/backend/internal/auth"
	"github.com/elocode/backend/internal/config"
	"github.com/elocode/backend/internal/database"
	"github.com/elocode/backend/internal/models"
	"github.com/elocode/backend/internal/queue"
	"github.com/elocode/backend/internal/sandbox"
	"github.com/elocode/backend/internal/ws"
)

const runTimeout = 10 * time.Second

func main() {
	cfg := config.Load()

	store, storage := database.Open(cfg.DatabaseURL)
	hub := ws.NewHub()
	redis := connectRedis(cfg.RedisURL)
	router := queue.NewRouter(hub, redis, func(m queue.MatchResult) {
		if err := store.AssignExpert(m.QuestionID, m.ExpertID, m.MatchedAt); err != nil {
			log.Printf("[Router] Could not save match: %v", err)
		}
	})
	restoreQueue(store, router)
	go router.AutoMatch()

	if cfg.SandboxEnabled {
		log.Println("[Sandbox] Running submitted code is ON. Programs run as this user: only use this where everyone who can sign in is trusted")
	}

	server := &api.Server{
		Store:          store,
		StorageName:    storage,
		Hub:            hub,
		Router:         router,
		Anonymizer:     api.NewAnonymizerClient(cfg.AnonymizerURL),
		Sandbox:        sandbox.NewRunner(cfg.SandboxEnabled, runTimeout),
		Tokens:         auth.NewTokens(cfg.JWTSecret),
		AllowedOrigins: cfg.AllowedOrigins,
		TrustedProxies: cfg.TrustedProxies,
		RedisStatus: func() string {
			switch {
			case redis == nil:
				return "disabled"
			case redis.Ping():
				return "connected"
			default:
				return "disconnected"
			}
		},
	}
	log.Printf("EloCode API listening on :%s", cfg.Port)
	log.Fatal(server.App().Listen(":" + cfg.Port))
}

func connectRedis(url string) *queue.RedisStreamClient {
	if url == "" {
		return nil
	}
	client, err := queue.NewRedisStreamClient(url)
	if err != nil {
		log.Printf("[Redis] WARNING: continuing without Redis: %v", err)
		return nil
	}
	return client
}

// restoreQueue puts open questions back into matchmaking after a restart.
func restoreQueue(store database.Store, router *queue.Router) {
	for page := 1; ; page++ {
		open, err := store.ListQuestions(database.QuestionFilter{Status: string(models.StatusOpen), Page: page, PerPage: 100})
		if err != nil {
			log.Printf("[Router] Could not restore the queue: %v", err)
			return
		}
		router.Restore(open.Data)
		if page >= open.TotalPages {
			return
		}
	}
}
