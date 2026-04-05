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

	"invisionu-sjt/api/internal/ai"
	"invisionu-sjt/api/internal/config"
	"invisionu-sjt/api/internal/db"
	"invisionu-sjt/api/internal/distance"
	"invisionu-sjt/api/internal/handler"
	apimiddleware "invisionu-sjt/api/internal/middleware"
	"invisionu-sjt/api/internal/model"
	rdb "invisionu-sjt/api/internal/redis"
	"invisionu-sjt/api/internal/store"
	"invisionu-sjt/api/internal/worker"

	"github.com/redis/go-redis/v9"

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
		case "demo":
			runSeed()
			runDemo()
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
	cohortStore := store.NewCohortStore(database)
	auditStore := store.NewAuditStore(database)

	// Handlers
	authHandler := handler.NewAuthHandler(userStore, cfg)
	questionsHandler := handler.NewQuestionsHandler(questionStore)
	attemptsHandler := handler.NewAttemptsHandler(attemptStore, analysisStore, questionStore, inviteStore, redisClient)
	analysisHandler := handler.NewAnalysisHandler(analysisStore, attemptStore)
	candidatesHandler := handler.NewCandidatesHandler(userStore, attemptStore, analysisStore, essayStore, auditStore)
	adminHandler := handler.NewAdminHandler(inviteStore, userStore, attemptStore, analysisStore, questionStore, cohortStore, auditStore)
	profileHandler := handler.NewProfileHandler(userStore)
	essayHandler := handler.NewEssayHandler(essayStore, attemptStore)
	sseHandler := handler.NewSSEHandler(analysisStore, attemptStore)
	qrHandler := handler.NewQRHandler(inviteStore)
	interviewStore := store.NewInterviewStore(database)
	notifStore := store.NewNotificationStore(database)
	webhookStore := store.NewWebhookStore(database)
	aiClient := ai.NewClient(cfg.AIProvider, cfg.AIAPIKey, cfg.AIModel, cfg.AIBaseURL)
	interviewHandler := handler.NewInterviewHandler(interviewStore, analysisStore, attemptStore, notifStore, aiClient)
	notifHandler := handler.NewNotificationHandler(notifStore)
	webhookHandler := handler.NewWebhookHandler(webhookStore)
	heatmapHandler := handler.NewHeatmapHandler(attemptStore, questionStore)
	prefsHandler := handler.NewPreferencesHandler(userStore)
	builderHandler := handler.NewBuilderHandler(questionStore, essayStore)
	myStatusHandler := handler.NewMyStatusHandler(attemptStore, analysisStore)

	// Configure CORS from env
	apimiddleware.SetCORSOrigins(cfg.CORSOrigins)

	// Router
	r := chi.NewRouter()
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.RequestID)
	r.Use(apimiddleware.SecurityHeaders)
	r.Use(apimiddleware.MaxBodySize(2 * 1024 * 1024)) // 2MB max body
	r.Use(apimiddleware.CORS)

	authMW := apimiddleware.AuthMiddleware(cfg.JWTSecret)
	committeeRole := apimiddleware.RequireRole(model.RoleCommittee, model.RoleAdmin)
	adminRole := apimiddleware.RequireRole(model.RoleAdmin)

	authRateLimit := apimiddleware.RateLimit(30, time.Minute) // 30 req/min per IP

	r.Route("/api/v1", func(r chi.Router) {
		// Auth routes (public, rate limited)
		r.Route("/auth", func(r chi.Router) {
			r.With(authRateLimit).Post("/register", authHandler.Register)
			r.With(authRateLimit).Post("/register/telegram", authHandler.RegisterTelegram)
			r.With(authRateLimit).Post("/login", authHandler.Login)
			r.With(authRateLimit).Post("/refresh", authHandler.Refresh)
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

		// My status (authenticated — candidate checks own status)
		r.With(authMW).Get("/my-status", myStatusHandler.GetMyStatus)

		// Candidates (committee + admin)
		r.With(authMW, committeeRole).Route("/candidates", func(r chi.Router) {
			r.Get("/", candidatesHandler.List)
			r.Get("/{id}", candidatesHandler.GetByID)
			r.Get("/{id}/pdf", candidatesHandler.GetPDF)
			r.Put("/{id}/status", candidatesHandler.UpdateStatus)
		})

		// Proctoring (authenticated)
		r.With(authMW).Post("/attempts/{id}/proctoring", candidatesHandler.SaveProctoring)

		// SSE stream (authenticated)
		r.With(authMW).Get("/analysis/{attempt_id}/stream", sseHandler.StreamAnalysis)

		// Notifications (authenticated)
		r.With(authMW).Route("/notifications", func(r chi.Router) {
			r.Get("/", notifHandler.List)
			r.Post("/{id}/read", notifHandler.MarkRead)
			r.Post("/read-all", notifHandler.MarkAllRead)
		})

		// Preferences (authenticated)
		r.With(authMW).Route("/preferences", func(r chi.Router) {
			r.Get("/", prefsHandler.GetPreferences)
			r.Put("/blind-mode", prefsHandler.ToggleBlindMode)
			r.Post("/onboarding-seen", prefsHandler.MarkOnboardingSeen)
		})

		// Interview simulator (authenticated)
		r.With(authMW).Route("/interviews", func(r chi.Router) {
			r.Post("/", interviewHandler.StartSession)
			r.Get("/{id}", interviewHandler.GetSession)
			r.Post("/{id}/messages", interviewHandler.SendMessage)
		})
		r.With(authMW, committeeRole).Get("/candidates/{candidate_id}/interviews", interviewHandler.ListSessions)

		// Behavioral heatmap (committee)
		r.With(authMW, committeeRole).Get("/candidates/{id}/behavioral", heatmapHandler.GetBehavioralTags)

		// Admin routes
		r.With(authMW, adminRole).Route("/admin", func(r chi.Router) {
			r.Post("/invites", adminHandler.CreateInvite)
			r.Get("/invites", adminHandler.ListInvites)
			r.Delete("/invites/{id}", adminHandler.DeleteInvite)
			r.Get("/export/csv", adminHandler.ExportCSV)
			r.Get("/stats", adminHandler.Stats)
			// Cohorts
			r.Post("/cohorts", adminHandler.CreateCohort)
			r.Get("/cohorts", adminHandler.ListCohorts)
			r.Delete("/cohorts/{id}", adminHandler.DeleteCohort)
			// Audit log
			r.Get("/audit", adminHandler.AuditLog)
			// QR codes
			r.Get("/invites/{id}/qr", qrHandler.GetQR)
			// Webhooks
			r.Post("/webhooks", webhookHandler.Create)
			r.Get("/webhooks", webhookHandler.List)
			r.Delete("/webhooks/{id}", webhookHandler.Delete)
			// Assessment builder
			r.Post("/questions", builderHandler.CreateQuestion)
			r.Put("/questions/{id}", builderHandler.UpdateQuestion)
			r.Put("/questions/{id}/toggle", builderHandler.ToggleQuestion)
			r.Get("/questions", func(w http.ResponseWriter, r *http.Request) {
				qs, err := questionStore.ListAll(r.Context())
				if err != nil {
					handler.WriteJSONPublic(w, http.StatusInternalServerError, map[string]string{"error": "internal", "code": "INTERNAL"})
					return
				}
				handler.WriteJSONPublic(w, http.StatusOK, map[string]interface{}{"questions": qs, "total": len(qs)})
			})
			r.Post("/essay-questions", builderHandler.CreateEssayQuestion)
		})
	})

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","time":"%s"}`, time.Now().Format(time.RFC3339))
	})

	// Start worker
	workerCtx, workerCancel := context.WithCancel(context.Background())
	var fallbacks []worker.FallbackConfig
	for _, fb := range cfg.AIFallbacks {
		fallbacks = append(fallbacks, worker.FallbackConfig{
			Name: fb.Provider, Provider: fb.Provider, APIKey: fb.APIKey, Model: fb.Model, BaseURL: fb.BaseURL,
		})
	}
	wrk, err := worker.New(redisClient, attemptStore, analysisStore, questionStore, userStore, essayStore, cfg.AIProvider, cfg.AIAPIKey, cfg.AIModel, cfg.AIBaseURL, fallbacks)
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
		Number       int                   `json:"number"`
		Technique    string                `json:"technique"`
		Dimension    int                   `json:"dimension"`
		Body         string                `json:"body"`
		Context      *string               `json:"context"`
		Options      []map[string]string   `json:"options"`
		IdealRanking map[string]int        `json:"ideal_ranking"`
	}

	var questions []seedQuestion
	if err := json.Unmarshal(content, &questions); err != nil {
		log.Fatalf("seed: parse questions: %v", err)
	}

	inserted := 0
	for _, q := range questions {
		optJSON, _ := json.Marshal(q.Options)
		idealJSON, _ := json.Marshal(q.IdealRanking)
		_, err := database.ExecContext(ctx,
			`INSERT INTO questions (number, technique, dimension, body, context, options, ideal_ranking)
			 VALUES ($1,$2,$3,$4,$5,$6,$7)
			 ON CONFLICT DO NOTHING`,
			q.Number, q.Technique, q.Dimension, q.Body, q.Context, optJSON, idealJSON,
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

func runDemo() {
	cfg, _ := config.Load()
	database, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("demo: db: %v", err)
	}
	defer database.Close()

	redisClient, err := rdb.Connect(cfg.RedisURL)
	if err != nil {
		log.Fatalf("demo: redis: %v", err)
	}

	ctx := context.Background()

	// Demo candidates with different backgrounds
	type demoCandidate struct {
		Email, Password, Name       string
		School, City, HomeLanguage  string
	}
	candidates := []demoCandidate{
		{"aisha@example.com", "Demo1234", "Aisha Nurlanova", "NIS Almaty", "Almaty", "trilingual"},
		{"daulet@example.com", "Demo1234", "Daulet Serikbayev", "СОШ №45", "Karaganda", "bilingual"},
		{"madina@example.com", "Demo1234", "Madina Akhmetova", "Сельская школа №3", "Аул Карой", "kazakh_only"},
		{"arman@example.com", "Demo1234", "Arman Tokayev", "БИЛ Астана", "Astana", "trilingual"},
		{"dana@example.com", "Demo1234", "Dana Ospanova", "Гимназия №1", "Shymkent", "bilingual"},
		{"nursultan@example.com", "Demo1234", "Nursultan Zhanibek", "Лицей №14", "Aktobe", "russian_only"},
		{"zarina@example.com", "Demo1234", "Zarina Bekturova", "Сельская школа им. Абая", "Аул Бесоба", "kazakh_only"},
		{"timur@example.com", "Demo1234", "Timur Akhmetov", "Школа №67", "Pavlodar", "bilingual"},
		{"aigerim@example.com", "Demo1234", "Aigerim Sultanova", "NIS Шымкент", "Shymkent", "trilingual"},
		{"bekzat@example.com", "Demo1234", "Bekzat Orazov", "СОШ посёлка Жаңаарқа", "Жаңаарқа", "kazakh_only"},
	}

	essayResponses := [][]string{
		{
			"When I was in 10th grade, I noticed that students from lower-income families were consistently excluded from the school's olympiad preparation program because it required expensive textbooks. I organized a book-sharing initiative and convinced three teachers to provide free after-school sessions. It wasn't perfect — I should have involved the administration earlier — but 12 students who otherwise couldn't afford it participated that year.",
			"My biggest failure was leading a volunteer project that completely fell apart. I tried to organize a city-wide cleanup campaign but didn't delegate properly — I burned out and the team lost motivation. I learned that leadership isn't about doing everything yourself. Now I always start by mapping who can own which piece before committing to a timeline.",
			"In my village, there's no youth center or library. I partnered with a local business to convert an unused storage room into a small study space with donated books and one computer with internet. It took 6 months of negotiation and fundraising. The biggest challenge was convincing skeptical adults that teenagers actually wanted a quiet place to study.",
			"In a group project for our biology class, one member — Arman — kept missing meetings and submitting late work. Instead of complaining to the teacher, I had a private conversation with him and discovered he was working evenings to help his family. We restructured the workload so his tasks could be done asynchronously. He ended up contributing some of the best research in our project.",
			"I noticed our school had no recycling system despite producing massive paper waste. Without asking permission first, I placed collection boxes in every classroom and arranged weekly pickups with a local recycling company. The administration was initially annoyed I hadn't gone through official channels, but when they saw it was working, they made it an official program.",
		},
		{
			"I think unfairness is bad and people should be treated equally. Once I saw someone being bullied and I told the teacher about it. The teacher handled the situation. I believe we should all stand up for what is right.",
			"I failed a math exam once. It was difficult. I studied harder next time and passed. I learned that hard work pays off and you should never give up on your goals.",
			"I helped organize a charity event at my school. We collected donations for orphanages. Many students participated and we raised a good amount of money. It was a positive experience for everyone involved.",
			"I worked with a classmate who was very different from me on a project. It was challenging at first but we found a way to work together. Communication was key to our success.",
			"In our school, the cafeteria food quality was declining. I wrote a formal complaint letter to the school principal outlining specific issues. After two weeks, the administration held a meeting with the catering company and improvements were made.",
		},
		{
			"In my аул, girls are often told that higher education is unnecessary because they will marry and stay home. When my older cousin was pressured to drop out after 9th grade, I spoke with her parents — my aunt and uncle — for three hours, showing them salary statistics and stories of successful Kazakh women with degrees. My aunt cried. My cousin is now in her second year at Nazarbayev University. I should have also spoken with the village elders who reinforce these norms, not just the immediate family.",
			"I tried to start an English-speaking club in our village school. I printed materials, prepared lessons, and advertised for weeks. Three people came to the first meeting, one to the second, zero to the third. I was devastated. I realized I had designed the club for students like me who already valued English, not for students who didn't see its relevance. When I relaunched it as a 'movie club' where we watched films with subtitles and discussed them, attendance grew to 15 regulars.",
			"Our village has one ambulance that serves 4,000 people across 30km. Response times average 40 minutes. I mapped every household's GPS coordinates and created a simple spreadsheet showing optimal pickup routes, cutting average time to 25 minutes. I presented this to the district health office. The hardest part was collecting data door-to-door in winter, on foot, because we don't have public transport.",
			"My lab partner Zhanar and I disagreed fundamentally on our biology research approach. She wanted a theoretical analysis; I wanted fieldwork. Instead of compromising with a weak hybrid, I proposed we each do our preferred method on the same question and compare results. The teacher gave us extra credit for the dual methodology. Zhanar's theoretical framework actually explained patterns I found in the field data that I couldn't interpret alone.",
			"There is no computer science education in our school — the 'informatics' teacher teaches basic Word and Excel. I taught myself Python from YouTube on a borrowed phone with unstable mobile internet. Then I started teaching 5 younger students. One of them, Askar, age 14, has now built a Telegram bot that helps farmers in our district check weather forecasts in Kazakh. I didn't create that — I just opened a door.",
		},
		// Arman — strong analytical, BIL student
		{
			"During a school debate tournament, the organizers assigned topics randomly and my opponent received a factually incorrect premise. Rather than exploiting this for an easy win, I raised the issue with judges before the round started. Some teammates criticized me for 'helping the enemy,' but I believed the integrity of the process mattered more than my personal victory. The judges corrected the topic, and I still won the debate on merit.",
			"I spent three months building a physics simulation app for our school lab. On presentation day, the app crashed in front of the entire faculty. I had tested it on my laptop but not on the school's older computers. The humiliation was intense. I learned to always test in the actual deployment environment. More importantly, I learned that public failure, while painful, taught me more than any private success.",
			"I organized a peer tutoring network at BIL connecting senior students with struggling juniors. The key innovation was matching by learning style, not just subject — visual learners with visual explainers, for example. In one semester, the average grades of participating juniors improved by 12%. The school adopted it as an official program the following year.",
			"Our math olympiad team had a toxic culture — the top performers mocked students who made errors during practice. I proposed a 'mistake of the week' tradition where we celebrated the most instructive error. Within a month, practice attendance doubled because students no longer feared judgment. We went from 3rd place regionally to 1st.",
			"I noticed that students from Kazakh-medium classes at our school had significantly less access to international competition materials, which were mostly in English or Russian. I organized a translation volunteer group — 8 students translating past olympiad problems into Kazakh. We translated 200+ problems in 4 months and published them as a free PDF that was downloaded 3,000 times across Kazakhstan.",
		},
		// Dana — good but conventional
		{
			"When I saw a classmate being excluded from group activities because of her appearance, I invited her to join our project team. It was awkward at first because the others didn't understand why I chose her. But she turned out to be incredibly creative, and our project won the school competition. I learned that diversity in teams leads to better outcomes.",
			"I tried to start a school newspaper but couldn't get enough contributors. After two issues with mostly my own writing, I had to stop. I think the mistake was not building a team before launching. If I did it again, I'd recruit writers first and only publish when we had a sustainable pipeline.",
			"I volunteered at a local hospital during summer break, helping organize patient records. It wasn't glamorous work, but I could see how disorganized files caused real delays in treatment. I suggested a color-coding system that the nurses adopted. Small changes can have meaningful impact.",
			"In a group project, two members couldn't agree on the research methodology. One wanted surveys, the other wanted interviews. I suggested we do both and compare the results. It was more work but gave us richer data. The teacher praised our mixed-methods approach.",
			"I organized a fundraiser for earthquake victims by selling handmade crafts at school. We raised about 50,000 tenge. It wasn't a huge amount, but the process of mobilizing 15 classmates and coordinating production taught me more about leadership than any textbook.",
		},
		// Nursultan — technically strong, low emotional intelligence
		{
			"I don't think it's my responsibility to fix systemic problems. If the school system is unfair, students should focus on excelling within it rather than trying to change it. I scored in the top 1% on the ENT, which proves that hard work within the existing system is sufficient.",
			"I haven't had any significant failures because I plan carefully. When I don't know something, I study until I do. My GPA is 5.0 and I've never received a grade below 4. I believe in preparation rather than learning from mistakes.",
			"I tutored younger students in mathematics for community service hours. The most effective approach was drilling practice problems repeatedly until they understood. Some students didn't improve, but that's because they didn't practice enough outside our sessions.",
			"In team projects, I usually end up doing most of the work because others don't meet my standards. I've learned it's faster to do things myself than to explain them to people who won't do it properly. The final product is always better when I maintain control.",
			"I built a website for our school's science department using React. The administration was impressed by the technical quality. I think technology is the most important skill for the future, and I plan to study computer science at a top university.",
		},
		// Zarina — rural, deeply reflective
		{
			"My grandmother raised me and my three siblings after our parents left for work in the city. She can't read, but she taught me that knowledge isn't just in books. When I got the highest ENT score in our district, she cried and said 'You will be the first.' I carry that weight and that honor every day.",
			"I tried to teach my grandmother to read using a method I found online. After weeks of practice, she could recognize some letters but not words. I failed. But she told me: 'You didn't fail — you showed me you believe I can learn, and no one has ever believed that before.' I realized impact isn't always measured in outcomes.",
			"There is no running water in half the homes in our village. I organized teenagers to document the water access problems — distances to wells, contamination issues, broken pipes. We created a report and sent it to the district akimat. Nothing changed for 8 months. Then a journalist picked up our report, and within a week, the akimat announced a repair plan.",
			"I am the only girl in my village who studies physics. The boys in my class made jokes about it for two years. I stopped trying to change their minds and focused on results. When I won the regional physics olympiad, the jokes stopped. But I wish I had also spoken up earlier — silence can look like acceptance.",
			"Our school has 12 computers for 400 students. I created a schedule that gave every class fair access, prioritizing students preparing for ENT. The previous system was first-come-first-served, which meant the same 20 students monopolized the lab. Some were angry at me for changing it.",
		},
		// Timur — average, honest
		{
			"Honestly, I haven't done anything heroic about injustice. But when a new kid from Uzbekistan joined our class and nobody talked to him because of his accent, I sat with him at lunch for a week until others started joining. It wasn't a grand gesture, but he told me later it made the difference between wanting to stay in school and wanting to leave.",
			"I failed my driving test three times. Each time I was sure I'd pass. By the third failure, I realized I had a pattern of overconfidence — I'd study just enough to feel ready but not enough to actually be ready. This pattern extended beyond driving into how I approached school exams too.",
			"I coach the junior basketball team at our school. We haven't won any major tournaments, but three kids who were at risk of dropping out stayed in school because of the team. Their parents told me basketball was the only reason they came to school regularly.",
			"I'm not the smartest person in any room, but I've been told I'm good at making sure everyone's voice is heard. In group projects, I naturally notice when someone hasn't spoken and ask for their input. Our chemistry teacher said this skill is rarer and more valuable than technical brilliance.",
			"I organized a weekly pickup football game in our neighborhood. It started with 6 people and grew to 30+ regulars from ages 12 to 45. There are no registration fees, no uniforms, no referees — just people showing up.",
		},
		// Aigerim — NIS, strong all-around
		{
			"At NIS, there's an unspoken hierarchy between students from Almaty/Astana and those from regions. When I overheard a classmate say 'she only got in because of the regional quota,' I organized a public data presentation showing that regional students' average GPA was actually higher than city students' by the second year.",
			"I was president of the debate club and made the decision to invite a controversial speaker. The backlash was intense. Students accused me of platforming harmful ideas. I should have held a pre-event discussion about the value of engaging with opposing viewpoints. The event itself was excellent but I damaged trust by not preparing the community.",
			"I developed a mobile app that connects elderly residents in Shymkent with student volunteers for errands, tech help, and companionship. Within 3 months, 120 seniors and 85 students were active users. The hardest part wasn't the code — it was convincing elderly people to trust an app.",
			"In our Model UN team, the strongest researcher and the strongest speaker refused to work together. Instead of forcing them into the same delegation, I restructured our preparation so they led separate working groups that fed into a combined strategy session. Both felt respected, and we won Best Delegation.",
			"I wrote a proposal to the Shymkent city government for converting abandoned lots into community gardens. The proposal was rejected twice before being approved on the third submission. Two gardens are now operational and feed approximately 40 families.",
		},
		// Bekzat — remote rural, raw talent
		{
			"In our school, the history teacher only taught from the Russian perspective. When I asked about Kazakh nomadic governance systems, he said 'that's not in the curriculum.' I found books in the district library and gave a presentation to my class about the Kazakh khanate's democratic traditions. Three other students then researched their own topics outside the curriculum.",
			"I wanted to participate in the national chemistry olympiad, but our school didn't have a chemistry lab. I failed the practical section completely — I had only read about experiments, never done one. The theoretical score was in the top 10. This taught me that knowledge without practice is incomplete.",
			"Our village's only shop charges 30-40% more than city prices because of transport costs. I calculated the markup, negotiated with a truck driver, and organized a monthly bulk purchase where 15 families pool their orders. We saved an average of 25% per family.",
			"I work on my family's farm before and after school. During harvest season, I missed two weeks of classes. My classmates covered for me by sharing notes and recording lessons on a phone. When another student's family had a crisis, I did the same without being asked.",
			"We have electricity only 16 hours a day. I wake up at 5am to study during the quiet hours. I built a solar-powered phone charger from a broken panel I found at the dump. It charges three phones simultaneously. Now five families use it. I want to study electrical engineering.",
		},
	}

	// Load questions
	rows, err := database.QueryContext(ctx, `SELECT id FROM questions WHERE active = TRUE ORDER BY number`)
	if err != nil {
		log.Fatalf("demo: load questions: %v", err)
	}
	var questionIDs []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		rows.Scan(&id)
		questionIDs = append(questionIDs, id)
	}
	rows.Close()

	// Load essay questions
	erows, err := database.QueryContext(ctx, `SELECT id FROM essay_questions WHERE active = TRUE ORDER BY number`)
	if err != nil {
		log.Fatalf("demo: load essay questions: %v", err)
	}
	var essayQuestionIDs []uuid.UUID
	for erows.Next() {
		var id uuid.UUID
		erows.Scan(&id)
		essayQuestionIDs = append(essayQuestionIDs, id)
	}
	erows.Close()

	if len(questionIDs) == 0 {
		log.Fatal("demo: no questions found — run seed first")
	}

	// Ranking pattern pools per candidate skill level
	// Each candidate uses a MIX of patterns — not the same one for all questions
	strongPatterns := []map[string]int{
		{"A": 1, "B": 2, "C": 3, "D": 4},
		{"A": 1, "B": 2, "C": 4, "D": 3},
		{"A": 1, "B": 3, "C": 2, "D": 4},
	}
	goodPatterns := []map[string]int{
		{"A": 1, "B": 2, "C": 3, "D": 4},
		{"A": 2, "B": 1, "C": 3, "D": 4},
		{"A": 1, "B": 3, "C": 2, "D": 4},
		{"A": 2, "B": 1, "C": 4, "D": 3},
	}
	averagePatterns := []map[string]int{
		{"A": 2, "B": 1, "C": 3, "D": 4},
		{"A": 2, "B": 3, "C": 1, "D": 4},
		{"A": 1, "B": 3, "C": 4, "D": 2},
		{"A": 3, "B": 1, "C": 2, "D": 4},
	}
	weakPatterns := []map[string]int{
		{"A": 3, "B": 2, "C": 1, "D": 4},
		{"A": 4, "B": 1, "C": 3, "D": 2},
		{"A": 2, "B": 4, "C": 1, "D": 3},
		{"A": 3, "B": 1, "C": 4, "D": 2},
	}

	// Assign skill levels to each candidate (determines answer quality)
	// Index matches candidates array: Aisha, Daulet, Madina, Arman, Dana, Nursultan, Zarina, Timur, Aigerim, Bekzat
	candidatePatternPools := [][]map[string]int{
		strongPatterns,  // Aisha — NIS elite, should score well
		averagePatterns, // Daulet — standard school, mixed results
		strongPatterns,  // Madina — rural but exceptional essays
		strongPatterns,  // Arman — BIL, analytical
		goodPatterns,    // Dana — conventional but solid
		weakPatterns,    // Nursultan — technically strong but low EQ
		goodPatterns,    // Zarina — rural, reflective
		goodPatterns,    // Timur — average, honest
		strongPatterns,  // Aigerim — NIS, strong all-around
		averagePatterns, // Bekzat — rural, raw talent
	}

	for i, c := range candidates {
		log.Printf("demo: creating candidate %s...", c.Name)

		// Create user
		hash, _ := bcrypt.GenerateFromPassword([]byte(c.Password), bcrypt.DefaultCost)
		var userID uuid.UUID
		err := database.QueryRowContext(ctx,
			`INSERT INTO users (email, password, role, locale, name) VALUES ($1, $2, 'candidate', 'en', $3)
			 ON CONFLICT (email) DO UPDATE SET name = EXCLUDED.name RETURNING id`,
			c.Email, string(hash), c.Name,
		).Scan(&userID)
		if err != nil {
			log.Printf("demo: create user %s: %v", c.Email, err)
			continue
		}

		// Save profile
		database.ExecContext(ctx,
			`UPDATE users SET school_name=$2, city=$3, home_language=$4, profile_completed=TRUE WHERE id=$1`,
			userID, c.School, c.City, c.HomeLanguage)

		// Calculate and save friction
		profile := distance.Calculate(distance.Profile{SchoolName: c.School, City: c.City})
		database.ExecContext(ctx,
			`UPDATE users SET school_type=$2, region_type=$3, friction_score=$4 WHERE id=$1`,
			userID, profile.SchoolType, profile.RegionType, profile.Score)

		// Create attempt
		var attemptID uuid.UUID
		err = database.QueryRowContext(ctx,
			`INSERT INTO attempts (user_id, channel, locale, started_at, completed_at) VALUES ($1, 'web', 'en', NOW(), NOW()) RETURNING id`,
			userID,
		).Scan(&attemptID)
		if err != nil {
			log.Printf("demo: create attempt: %v", err)
			continue
		}

		// Insert answers — vary ranking per question using candidate's skill pool
		pool := candidatePatternPools[i%len(candidatePatternPools)]
		for j, qID := range questionIDs {
			pattern := pool[j%len(pool)]
			rankJSON, _ := json.Marshal(pattern)
			database.ExecContext(ctx,
				`INSERT INTO answers (attempt_id, question_id, rankings) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`,
				attemptID, qID, rankJSON)
		}

		// Insert essay answers
		for j, eqID := range essayQuestionIDs {
			if j < len(essayResponses[i]) {
				database.ExecContext(ctx,
					`INSERT INTO essay_answers (attempt_id, essay_question_id, response) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`,
					attemptID, eqID, essayResponses[i][j])
			}
		}

		// Create analysis and enqueue for AI scoring
		database.ExecContext(ctx,
			`INSERT INTO analyses (attempt_id, status) VALUES ($1, 'pending') ON CONFLICT (attempt_id) DO NOTHING`,
			attemptID)

		redisClient.XAdd(ctx, &redis.XAddArgs{
			Stream: "analysis:queue",
			Values: map[string]interface{}{"attempt_id": attemptID.String()},
		})

		log.Printf("demo: candidate %s created (attempt %s), queued for AI scoring", c.Name, attemptID)
	}

	// Also create a committee user so you can view the dashboard
	hash, _ := bcrypt.GenerateFromPassword([]byte("committee123"), bcrypt.DefaultCost)
	database.ExecContext(ctx,
		`INSERT INTO users (email, password, role, locale, name) VALUES ('committee@invisionu.kz', $1, 'committee', 'en', 'Committee Member')
		 ON CONFLICT (email) DO NOTHING`, string(hash))
	log.Println("demo: committee user created — committee@invisionu.kz / committee123")

	log.Println("demo: all candidates queued for scoring. Start the API server to process them.")
	log.Println("")
	log.Println("=== LOGIN CREDENTIALS ===")
	log.Println("Admin:     admin@invisionu.kz / admin123")
	log.Println("Committee: committee@invisionu.kz / committee123")
	log.Println("Candidate: aisha@example.com / demo12345")
	log.Println("Candidate: daulet@example.com / demo12345")
	log.Println("Candidate: madina@example.com / demo12345")
	log.Println("=========================")
}
