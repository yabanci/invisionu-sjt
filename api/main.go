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
		{"aisha@example.com", "demo12345", "Aisha Nurlanova", "NIS Almaty", "Almaty", "trilingual"},
		{"daulet@example.com", "demo12345", "Daulet Serikbayev", "СОШ №45", "Karaganda", "bilingual"},
		{"madina@example.com", "demo12345", "Madina Akhmetova", "Сельская школа №3", "Аул Карой", "kazakh_only"},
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

	// Ranking patterns: good, mediocre, excellent
	rankingPatterns := []map[string]int{
		{"A": 1, "B": 2, "C": 3, "D": 4}, // good
		{"A": 2, "B": 1, "C": 3, "D": 4}, // mediocre
		{"A": 1, "B": 2, "C": 4, "D": 3}, // excellent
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

		// Insert answers with ranking pattern
		pattern := rankingPatterns[i%len(rankingPatterns)]
		for _, qID := range questionIDs {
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
