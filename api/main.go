package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/joho/godotenv"

	"invisionu-sjt/api/internal/config"
	"invisionu-sjt/api/internal/db"
	"invisionu-sjt/api/internal/handler"
	apimiddleware "invisionu-sjt/api/internal/middleware"
	"invisionu-sjt/api/internal/model"
	rdb "invisionu-sjt/api/internal/redis"
	"invisionu-sjt/api/internal/store"
	"invisionu-sjt/api/internal/worker"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Load .env in development
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file, reading from environment")
	}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			runMigrations()
			return
		case "seed":
			runSeed()
			return
		}
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer database.Close()

	redisClient, err := rdb.Connect(cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}

	// Apply migrations
	if err := migrateDB(database); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	// Stores
	userStore := store.NewUserStore(database)
	questionStore := store.NewQuestionStore(database)
	attemptStore := store.NewAttemptStore(database)
	analysisStore := store.NewAnalysisStore(database)
	inviteStore := store.NewInviteStore(database)

	essayStore := store.NewEssayStore(database)

	// Handlers
	authHandler := handler.NewAuthHandler(userStore, cfg)
	questionsHandler := handler.NewQuestionsHandler(questionStore)
	attemptsHandler := handler.NewAttemptsHandler(attemptStore, analysisStore, questionStore, redisClient)
	analysisHandler := handler.NewAnalysisHandler(analysisStore, attemptStore)
	candidatesHandler := handler.NewCandidatesHandler(userStore, attemptStore, analysisStore, essayStore)
	adminHandler := handler.NewAdminHandler(inviteStore, userStore, attemptStore, analysisStore, questionStore)
	profileHandler := handler.NewProfileHandler(userStore)
	essayHandler := handler.NewEssayHandler(essayStore, attemptStore)

	// Configure CORS from env
	apimiddleware.SetCORSOrigins(cfg.CORSOrigins)

	// Router
	r := chi.NewRouter()
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.RequestID)
	r.Use(apimiddleware.CORS)

	authMW := apimiddleware.AuthMiddleware(cfg.JWTSecret)
	committeeRole := apimiddleware.RequireRole(model.RoleCommittee, model.RoleAdmin)
	adminRole := apimiddleware.RequireRole(model.RoleAdmin)

	r.Route("/api/v1", func(r chi.Router) {
		// Auth routes (public)
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.Refresh)
			r.With(authMW).Post("/logout", authHandler.Logout)
		})

		// Questions (authenticated)
		r.With(authMW).Route("/questions", func(r chi.Router) {
			r.Get("/", questionsHandler.List)
			r.Get("/{id}", questionsHandler.GetByID)
		})

		// Attempts (authenticated)
		r.With(authMW).Route("/attempts", func(r chi.Router) {
			r.Post("/", attemptsHandler.Create)
			r.Get("/{id}", attemptsHandler.GetByID)
			r.Post("/{id}/answers", attemptsHandler.SubmitAnswers)
			r.Post("/{id}/essays", essayHandler.SubmitEssays)
			r.Post("/{id}/complete", attemptsHandler.Complete)
		})

		// Essay questions (authenticated)
		r.With(authMW).Get("/essays/questions", essayHandler.ListQuestions)

		// Profile (authenticated, candidate)
		r.With(authMW).Route("/profile", func(r chi.Router) {
			r.Get("/", profileHandler.GetProfile)
			r.Post("/", profileHandler.PostProfile)
		})

		// Analysis (authenticated)
		r.With(authMW).Get("/analysis/{attempt_id}", analysisHandler.GetByAttemptID)

		// Candidates (committee + admin)
		r.With(authMW, committeeRole).Route("/candidates", func(r chi.Router) {
			r.Get("/", candidatesHandler.List)
			r.Get("/{id}", candidatesHandler.GetByID)
			r.Get("/{id}/pdf", candidatesHandler.GetPDF)
		})

		// Admin routes
		r.With(authMW, adminRole).Route("/admin", func(r chi.Router) {
			r.Post("/invites", adminHandler.CreateInvite)
			r.Get("/invites", adminHandler.ListInvites)
			r.Delete("/invites/{id}", adminHandler.DeleteInvite)
			r.Get("/export/csv", adminHandler.ExportCSV)
			r.Get("/stats", adminHandler.Stats)
		})
	})

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","time":"%s"}`, time.Now().Format(time.RFC3339))
	})

	// Start worker
	workerCtx, workerCancel := context.WithCancel(context.Background())
	wrk, err := worker.New(redisClient, attemptStore, analysisStore, questionStore, userStore, essayStore, cfg.AIProvider, cfg.AIAPIKey, cfg.AIModel, cfg.AIBaseURL)
	if err != nil {
		log.Fatalf("worker init: %v", err)
	}
	go wrk.Start(workerCtx)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Graceful shutdown
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		log.Printf("server: listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	<-done
	log.Println("server: shutting down...")
	workerCancel()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server: shutdown error: %v", err)
	}

	log.Println("server: stopped")
}

func migrateDB(database *sql.DB) error {
	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(filename), "internal", "db", "migrations")

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("migrateDB: read dir: %w", err)
	}

	var files []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(files)

	ctx := context.Background()
	_, err = database.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version INT PRIMARY KEY, applied_at TIMESTAMPTZ DEFAULT NOW())`)
	if err != nil {
		return fmt.Errorf("migrateDB: create table: %w", err)
	}

	for i, f := range files {
		version := i + 1
		var exists bool
		if err := database.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)`, version).Scan(&exists); err != nil {
			return fmt.Errorf("migrateDB: check v%d: %w", version, err)
		}
		if exists {
			continue
		}

		content, err := os.ReadFile(f)
		if err != nil {
			return fmt.Errorf("migrateDB: read v%d: %w", version, err)
		}

		if _, err := database.ExecContext(ctx, string(content)); err != nil {
			return fmt.Errorf("migrateDB: exec v%d: %w", version, err)
		}

		if _, err := database.ExecContext(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, version); err != nil {
			return fmt.Errorf("migrateDB: record v%d: %w", version, err)
		}

		log.Printf("migration v%d applied: %s", version, filepath.Base(f))
	}
	return nil
}

func runMigrations() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file")
	}
	cfg, _ := config.Load()
	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer database.Close()

	// Find migration files
	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(filename), "internal", "db", "migrations")

	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Fatalf("migrations dir: %v", err)
	}

	var files []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(files)

	ctx := context.Background()

	// Create migrations table
	_, err = database.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version INT PRIMARY KEY, applied_at TIMESTAMPTZ DEFAULT NOW())`)
	if err != nil {
		log.Fatalf("create migrations table: %v", err)
	}

	for i, f := range files {
		version := i + 1
		var exists bool
		row := database.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)`, version)
		if err := row.Scan(&exists); err != nil {
			log.Printf("migration %d: check error: %v", version, err)
			continue
		}
		if exists {
			log.Printf("migration %d: already applied", version)
			continue
		}

		content, err := os.ReadFile(f)
		if err != nil {
			log.Fatalf("migration %d: read: %v", version, err)
		}

		if _, err := database.ExecContext(ctx, string(content)); err != nil {
			log.Fatalf("migration %d: exec: %v", version, err)
		}

		_, err = database.ExecContext(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, version)
		if err != nil {
			log.Fatalf("migration %d: record: %v", version, err)
		}

		log.Printf("migration %d: applied %s", version, filepath.Base(f))
	}

	log.Println("migrations: done")
}

func runSeed() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file")
	}
	cfg, _ := config.Load()
	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer database.Close()

	runMigrations()

	ctx := context.Background()

	// Seed admin user
	hash, _ := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
	adminEmail := cfg.AdminEmail
	var adminID uuid.UUID
	err = database.QueryRowContext(ctx,
		`INSERT INTO users (email, password, role, locale, name) VALUES ($1, $2, 'admin', 'en', 'Admin')
		 ON CONFLICT (email) DO UPDATE SET password = EXCLUDED.password
		 RETURNING id`,
		adminEmail, string(hash),
	).Scan(&adminID)
	if err != nil {
		log.Fatalf("seed admin: %v", err)
	}
	log.Printf("seed: admin user %s (id: %s)", adminEmail, adminID)

	// Load and seed questions
	seedFile := filepath.Join(filepath.Dir(os.Args[0]), "..", "questions_seed.json")
	if _, err := os.Stat(seedFile); err != nil {
		// Try relative path
		seedFile = "questions_seed.json"
	}
	if _, err := os.Stat(seedFile); err != nil {
		seedFile = "/app/questions_seed.json"
	}

	content, err := os.ReadFile(seedFile)
	if err != nil {
		log.Printf("seed: questions_seed.json not found (%v), using fallback 10 questions", err)
		content = fallbackQuestions()
	}

	type seedQuestion struct {
		Number    int                   `json:"number"`
		Technique string                `json:"technique"`
		Dimension int                   `json:"dimension"`
		Body      string                `json:"body"`
		Context   *string               `json:"context"`
		Options   []map[string]string   `json:"options"`
	}

	var questions []seedQuestion
	if err := json.Unmarshal(content, &questions); err != nil {
		log.Fatalf("seed: parse questions: %v", err)
	}

	inserted := 0
	for _, q := range questions {
		optJSON, _ := json.Marshal(q.Options)
		_, err := database.ExecContext(ctx,
			`INSERT INTO questions (number, technique, dimension, body, context, options)
			 VALUES ($1,$2,$3,$4,$5,$6)
			 ON CONFLICT DO NOTHING`,
			q.Number, q.Technique, q.Dimension, q.Body, q.Context, optJSON,
		)
		if err != nil {
			log.Printf("seed: insert q%d: %v", q.Number, err)
		} else {
			inserted++
		}
	}
	log.Printf("seed: inserted %d questions", inserted)

	// Seed essay questions
	essaySeedFile := filepath.Join(filepath.Dir(os.Args[0]), "..", "essay_questions_seed.json")
	if _, err := os.Stat(essaySeedFile); err != nil {
		essaySeedFile = "essay_questions_seed.json"
	}
	if _, err := os.Stat(essaySeedFile); err != nil {
		essaySeedFile = "/app/essay_questions_seed.json"
	}

	essayContent, err := os.ReadFile(essaySeedFile)
	if err != nil {
		log.Printf("seed: essay_questions_seed.json not found (%v), skipping", err)
	} else {
		type seedEssay struct {
			Number    int    `json:"number"`
			Body      string `json:"body"`
			Dimension int    `json:"dimension"`
		}
		var essayQuestions []seedEssay
		if err := json.Unmarshal(essayContent, &essayQuestions); err != nil {
			log.Printf("seed: parse essay questions: %v", err)
		} else {
			essayInserted := 0
			for _, eq := range essayQuestions {
				_, err := database.ExecContext(ctx,
					`INSERT INTO essay_questions (number, body, dimension)
					 VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
					eq.Number, eq.Body, eq.Dimension)
				if err != nil {
					log.Printf("seed: insert essay q%d: %v", eq.Number, err)
				} else {
					essayInserted++
				}
			}
			log.Printf("seed: inserted %d essay questions", essayInserted)
		}
	}

	// Create 5 invite links
	for i := 0; i < 5; i++ {
		var token string
		err := database.QueryRowContext(ctx,
			`INSERT INTO invites (created_by, expires_at) VALUES ($1, $2) RETURNING token`,
			adminID, time.Now().Add(30*24*time.Hour),
		).Scan(&token)
		if err != nil {
			log.Printf("seed: invite %d: %v", i+1, err)
		} else {
			log.Printf("seed: invite token: %s", token)
		}
	}

	log.Println("seed: done")
}

func fallbackQuestions() []byte {
	type opt struct {
		Label string `json:"label"`
		Text  string `json:"text"`
	}
	type q struct {
		Number    int    `json:"number"`
		Technique string `json:"technique"`
		Dimension int    `json:"dimension"`
		Body      string `json:"body"`
		Options   []opt  `json:"options"`
	}
	questions := make([]q, 0, 10)
	for dim := 1; dim <= 5; dim++ {
		for i := 0; i < 2; i++ {
			n := (dim-1)*2 + i + 1
			questions = append(questions, q{
				Number: n, Technique: "FC", Dimension: dim,
				Body: fmt.Sprintf("Question %d dimension %d", n, dim),
				Options: []opt{
					{Label: "A", Text: "Option A"},
					{Label: "B", Text: "Option B"},
					{Label: "C", Text: "Option C"},
					{Label: "D", Text: "Option D"},
				},
			})
		}
	}
	b, _ := json.Marshal(questions)
	return b
}
