# Claude Code Prompt — inVision U SJT Platform

## Context

You are building a **Situational Judgment Test (SJT) platform** for inVision U (a university by inDrive, Kazakhstan).
The platform screens candidates for leadership potential using 100 psychometric questions.
A `questions.docx` file is provided alongside this prompt — parse it to extract all questions, options, dimension tags, and technique tags.

This will be demoed at **Decentrathon 5.0 hackathon**. Quality, scalability, and clean architecture matter.

---

## What You Are Building

A full-stack platform with three user roles:

- **Candidate** — takes the SJT test (web app + Telegram bot)
- **Committee** — reviews candidate profiles, scores, flags, and interview recommendations (web dashboard)
- **Admin** — manages sessions, uploads question sets, exports data

AI analysis runs after a candidate submits: Claude API scores their answers across 10 dimensions, generates red flags, and produces interview recommendations.

---

## Tech Stack

### Backend
- **Language:** Go (Golang) — single binary per service
- **Framework:** `chi` router for HTTP, `gorilla/websocket` if needed
- **Database:** PostgreSQL (primary store) + Redis (sessions, rate limiting, caching)
- **Queue:** Redis Streams for async AI analysis jobs (no external broker needed)
- **Auth:** JWT (access + refresh tokens), role-based (candidate / committee / admin)
- **AI:** Anthropic Claude API (`claude-sonnet-4-5` model) via direct HTTP calls — no SDK
- **PDF generation:** `go-pdf` or `chromedp` headless Chrome for PDF reports
- **i18n:** JSON locale files — `ru`, `en`, `kk` (Kazakh)
- **Config:** environment variables only, loaded via `godotenv` in dev

### Frontend (Web)
- **Framework:** Next.js 14 (App Router) + TypeScript
- **Styling:** Tailwind CSS
- **State:** Zustand for client state, React Query for server state
- **Charts:** Recharts for radar/spider chart (10-dimension profile)
- **i18n:** `next-intl`
- **Three separate views:** `/test` (candidate), `/dashboard` (committee), `/admin`

### Telegram Bot
- **Library:** `go-telegram-bot-api`
- **Shares the same backend API** — no separate logic, just a thin transport layer
- **Inline keyboard** for answer selection (①②③④)
- **State machine** stored in Redis: tracks current question index per user

### Infrastructure
- **Containerization:** Docker + Docker Compose (every service is its own image)
- **Free deployment:** Railway.app (supports Docker Compose, free tier, no credit card for basic deploy)
- **Reverse proxy:** Caddy (automatic HTTPS on Railway)
- **Services in compose:**
  - `api` — Go backend
  - `bot` — Go Telegram bot
  - `web` — Next.js frontend
  - `postgres` — PostgreSQL 16
  - `redis` — Redis 7
  - `caddy` — reverse proxy

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────┐
│                   Docker Compose                     │
│                                                     │
│  ┌──────────┐   ┌──────────┐   ┌─────────────────┐ │
│  │  Next.js │   │  Go Bot  │   │   Caddy (proxy) │ │
│  │  :3000   │   │ Telegram │   │   :80 / :443    │ │
│  └────┬─────┘   └────┬─────┘   └────────┬────────┘ │
│       │              │                  │           │
│       └──────────────┴──────────────────┘           │
│                       │                             │
│              ┌─────────▼────────┐                   │
│              │   Go API :8080   │                   │
│              │                  │                   │
│              │  /auth           │                   │
│              │  /sessions       │                   │
│              │  /candidates     │                   │
│              │  /analysis       │                   │
│              │  /admin          │                   │
│              └──┬──────────┬───┘                   │
│                 │          │                        │
│         ┌───────▼──┐  ┌────▼──────┐                │
│         │PostgreSQL│  │  Redis    │                 │
│         │  :5432   │  │  :6379    │                 │
│         └──────────┘  └───────────┘                │
└─────────────────────────────────────────────────────┘
```

---

## Database Schema

```sql
-- Users & auth
CREATE TABLE users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email       TEXT UNIQUE,
    telegram_id BIGINT UNIQUE,
    role        TEXT NOT NULL CHECK (role IN ('candidate','committee','admin')),
    locale      TEXT NOT NULL DEFAULT 'ru',
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE sessions (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    token        TEXT UNIQUE NOT NULL,
    user_id      UUID REFERENCES users(id),
    expires_at   TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ DEFAULT NOW()
);

-- Question bank (loaded from docx on startup/admin upload)
CREATE TABLE questions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    number      INT NOT NULL,
    technique   TEXT NOT NULL,   -- FC, RS, PB, FR, TF, DT
    dimension   INT NOT NULL,    -- 1–10
    body_ru     TEXT NOT NULL,
    body_en     TEXT NOT NULL,
    body_kk     TEXT NOT NULL,
    context_ru  TEXT,
    context_en  TEXT,
    context_kk  TEXT,
    options     JSONB NOT NULL,  -- [{label:"A", text_ru:"...", text_en:"...", text_kk:"..."}]
    active      BOOLEAN DEFAULT TRUE,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- Test attempts
CREATE TABLE attempts (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID REFERENCES users(id),
    invite_token TEXT,           -- for link-based access without account
    started_at   TIMESTAMPTZ DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    channel      TEXT CHECK (channel IN ('web','telegram')),
    locale       TEXT DEFAULT 'ru'
);

CREATE TABLE answers (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    attempt_id   UUID REFERENCES attempts(id),
    question_id  UUID REFERENCES questions(id),
    rankings     JSONB NOT NULL,  -- {"A":1,"B":3,"C":2,"D":4} (1=Most Me, 4=Least Me)
    answered_at  TIMESTAMPTZ DEFAULT NOW()
);

-- AI analysis results
CREATE TABLE analyses (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    attempt_id      UUID REFERENCES attempts(id) UNIQUE,
    status          TEXT DEFAULT 'pending', -- pending|processing|done|failed
    dimension_scores JSONB,   -- {1: 82, 2: 67, ...} scores 0-100
    red_flags       JSONB,    -- [{dimension: 3, severity: "high", note: "..."}]
    interview_recs  JSONB,    -- [{dimension: 3, question: "Tell me about...", why: "..."}]
    consistency_score INT,    -- 0-100, cross-pair consistency
    raw_response    TEXT,     -- full Claude response for audit
    tokens_used     INT,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- Invite links (admin creates, candidates use)
CREATE TABLE invites (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    token       TEXT UNIQUE NOT NULL DEFAULT encode(gen_random_bytes(16), 'hex'),
    created_by  UUID REFERENCES users(id),
    used_by     UUID REFERENCES users(id),
    used_at     TIMESTAMPTZ,
    expires_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);
```

---

## API Routes

```
POST   /api/v1/auth/register          -- email+password or telegram init
POST   /api/v1/auth/login
POST   /api/v1/auth/refresh
POST   /api/v1/auth/logout

GET    /api/v1/questions              -- returns all active questions (paginated)
GET    /api/v1/questions/:id

POST   /api/v1/attempts               -- start a new attempt
GET    /api/v1/attempts/:id           -- get attempt state (for resume)
POST   /api/v1/attempts/:id/answers   -- submit answers (batch or one-by-one)
POST   /api/v1/attempts/:id/complete  -- finalize → triggers async AI analysis

GET    /api/v1/analysis/:attempt_id   -- poll for analysis result (status + data)

-- Committee routes (role: committee | admin)
GET    /api/v1/candidates             -- list all candidates with scores
GET    /api/v1/candidates/:id         -- full profile + analysis
GET    /api/v1/candidates/:id/pdf     -- generate + stream PDF report

-- Admin routes (role: admin)
GET    /api/v1/admin/invites          -- list invites
POST   /api/v1/admin/invites          -- create invite link(s)
DELETE /api/v1/admin/invites/:id
POST   /api/v1/admin/questions/upload -- upload new questions.docx
GET    /api/v1/admin/export/csv       -- export all results as CSV
GET    /api/v1/admin/stats            -- aggregate stats
```

---

## AI Analysis — Token Optimization (Critical)

This is the most expensive part. Optimize aggressively.

### Strategy

Instead of sending all 100 answers to Claude at once (expensive, slow), use a **two-pass approach**:

**Pass 1 — Scoring (cheap, structured)**
Send only answer rankings as a compact JSON. Ask Claude to return ONLY a JSON object — no prose.

```
System: You are a psychometric scoring engine. Return ONLY valid JSON, no explanation.

User: Score this SJT attempt across 10 leadership dimensions.
Dimensions: 1=ChallengeInjustice 2=GrowthMindset 3=CommunityImpact 
4=Teamwork 5=Initiative 6=Integrity 7=Resilience 8=LeadershipNoStatus 
9=InterdisciplinaryThinking 10=AccessEquity

Technique weights: FC=1.2 RS=1.3 PB=1.1 FR=0.9 TF=1.0 DT=1.0
Cross-pair consistency bonus/penalty applied to paired questions.

Answers (question_number: {A_rank, B_rank, C_rank, D_rank}, technique, dimension):
[COMPACT JSON — see format below]

Return: {"scores":{1:int,2:int,...,10:int},"consistency":int,"pair_flags":[{pair:int,delta:int}]}
```

Compact answer format (minimal tokens):
```json
[{"n":1,"t":"FC","d":1,"r":{"A":1,"B":3,"C":2,"D":4}},...]
```

**Pass 2 — Insights (only for flagged dimensions)**
Only run Pass 2 for dimensions where score < 60 OR consistency delta > 30.
Send question text + answers only for those dimensions. Ask for red flags + interview questions.

```
System: You are an expert talent assessor for inVision U leadership program.
Be specific, evidence-based, and concise. Return ONLY JSON.

User: Generate insights for low-scoring dimensions.
Candidate scored low on: [dim names]
Relevant answers: [only the flagged questions with their text + rankings]

Return: {
  "red_flags": [{"dim":int,"severity":"low|medium|high","note":"...max 80 chars"}],
  "interview_recs": [{"dim":int,"question":"...","why":"...max 60 chars"}]
}
```

### Token Budget
- Pass 1: ~800 input tokens, ~150 output tokens
- Pass 2: ~600–1200 input tokens (only flagged dims), ~300 output tokens
- **Total per candidate: ~2000 tokens max** vs ~6000+ if sent all at once
- Cache question texts in Redis (they don't change) — only send answer data to API

### Implementation
```go
type AnalysisJob struct {
    AttemptID  uuid.UUID
    Answers    []CompactAnswer
    Questions  map[uuid.UUID]Question  // from cache
}

// Worker reads from Redis Stream "analysis:queue"
func (w *Worker) Process(job AnalysisJob) error {
    // Pass 1
    scores, consistency, flags := w.scorePass(job)
    
    // Pass 2 — only if needed
    var insights *Insights
    flaggedDims := getDimsBelow(scores, 60)
    if len(flaggedDims) > 0 {
        insights = w.insightPass(job, flaggedDims, flags)
    }
    
    return w.store.SaveAnalysis(job.AttemptID, scores, consistency, insights)
}
```

---

## Telegram Bot Flow

```
/start → detect language → show welcome → ask for invite token OR login
  ↓
Validate token → create/link user → show instructions
  ↓
Send Q1 with inline keyboard:
  ┌─────────────────────────────────┐
  │  Вопрос 1/100                   │
  │  [FC · Dimension 1]             │
  │                                 │
  │  <scenario text>                │
  │  <context italic>               │
  │                                 │
  │  Оцени каждый вариант (1=Most)  │
  │                                 │
  │  A. <option text>               │
  │  [①] [②] [③] [④]              │
  │                                 │
  │  B. <option text>               │
  │  [①] [②] [③] [④]              │
  │  ...                            │
  └─────────────────────────────────┘

State in Redis: attempt:{telegram_id} → {attempt_id, current_q, answers[]}
TTL: 72 hours (resume support)

On complete → POST /api/v1/attempts/:id/complete → show "Анализируем..."
Poll every 5s → when done → show summary card with scores
```

**Important bot UX rules:**
- Edit the same message (not send new ones) to avoid spam
- Show progress: "Вопрос 23/100 · Измерение 3"
- Allow `/pause` to save state, `/resume` to continue
- Handle `/cancel` gracefully — save partial answers

---

## Web Frontend Structure

```
/                     → landing (ru/en/kk) with "Начать тест" button
/test                 → candidate test flow (SPA, no page reloads between questions)
/test/complete        → "Спасибо, анализируем..." with polling
/dashboard            → committee: list of candidates with mini radar charts
/dashboard/:id        → full candidate profile, radar, flags, interview questions
/admin                → invite management, question upload, CSV export, stats
/login                → email+password or magic link
```

**Test flow UX:**
- One question per screen, no scrolling
- Progress bar at top: 23/100
- Each option row: text + 4 radio buttons (①②③④)
- Validation: all 4 options must have unique ranks before Next
- Auto-save answers every 5 questions to backend (resume support)
- Keyboard shortcuts: 1-4 for rank selection, Enter for next

**Dashboard radar chart:**
- 10-axis spider chart using Recharts
- Color coding: green ≥75, amber 50-74, red <50
- Hover shows dimension name + score + consistency note
- Red flags listed below chart with severity badges
- Interview recommendations in collapsible section

---

## Internationalization

Three locales: `ru` (default), `en`, `kk`

```
/locales/
  ru.json
  en.json
  kk.json
```

Question texts stored per-locale in DB (body_ru, body_en, body_kk).
UI strings in locale files.
User locale preference stored in DB, overridable per-session.
Bot detects language from Telegram `language_code`, defaults to `ru`.

---

## Project Structure

```
invisionu-sjt/
├── docker-compose.yml
├── Caddyfile
├── .env.example
├── README.md
│
├── api/                          # Go backend
│   ├── Dockerfile
│   ├── go.mod
│   ├── main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── db/                   # postgres connection + migrations
│   │   │   └── migrations/       # SQL migration files
│   │   ├── redis/
│   │   ├── auth/                 # JWT logic
│   │   ├── handler/              # HTTP handlers per domain
│   │   │   ├── auth.go
│   │   │   ├── questions.go
│   │   │   ├── attempts.go
│   │   │   ├── analysis.go
│   │   │   ├── candidates.go
│   │   │   ├── admin.go
│   │   │   └── pdf.go
│   │   ├── model/                # domain structs
│   │   ├── store/                # DB queries (sqlx, no ORM)
│   │   ├── worker/               # async analysis worker
│   │   │   ├── worker.go
│   │   │   └── claude.go         # Anthropic API calls
│   │   ├── parser/               # docx question parser
│   │   └── middleware/
│   └── pkg/
│       └── i18n/
│
├── bot/                          # Go Telegram bot
│   ├── Dockerfile
│   ├── go.mod
│   ├── main.go
│   └── internal/
│       ├── state/                # Redis state machine
│       ├── handler/              # command + callback handlers
│       └── client/               # API client (calls backend)
│
└── web/                          # Next.js frontend
    ├── Dockerfile
    ├── package.json
    ├── src/
    │   ├── app/
    │   │   ├── [locale]/
    │   │   │   ├── page.tsx       # landing
    │   │   │   ├── test/
    │   │   │   ├── dashboard/
    │   │   │   └── admin/
    │   ├── components/
    │   │   ├── RadarChart.tsx
    │   │   ├── QuestionCard.tsx
    │   │   ├── FlagBadge.tsx
    │   │   └── ...
    │   ├── lib/
    │   └── locales/
    └── public/
```

---

## Docker Compose

```yaml
version: '3.9'

services:
  postgres:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: sjt
      POSTGRES_USER: sjt
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U sjt"]
      interval: 5s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    command: redis-server --maxmemory 128mb --maxmemory-policy allkeys-lru
    volumes:
      - redisdata:/data

  api:
    build: ./api
    environment:
      DATABASE_URL: postgres://sjt:${POSTGRES_PASSWORD}@postgres:5432/sjt
      REDIS_URL: redis://redis:6379
      ANTHROPIC_API_KEY: ${ANTHROPIC_API_KEY}
      JWT_SECRET: ${JWT_SECRET}
      PORT: 8080
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_started
    restart: unless-stopped

  bot:
    build: ./bot
    environment:
      TELEGRAM_TOKEN: ${TELEGRAM_TOKEN}
      API_URL: http://api:8080
      REDIS_URL: redis://redis:6379
    depends_on:
      - api
      - redis
    restart: unless-stopped

  web:
    build: ./web
    environment:
      NEXT_PUBLIC_API_URL: ${PUBLIC_API_URL}
    depends_on:
      - api
    restart: unless-stopped

  caddy:
    image: caddy:2-alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./Caddyfile:/etc/caddy/Caddyfile
      - caddy_data:/data
    depends_on:
      - api
      - web

volumes:
  pgdata:
  redisdata:
  caddy_data:
```

---

## Deployment — Railway.app (Free Tier)

Railway supports Docker Compose natively. Steps to deploy:

1. Push code to GitHub
2. Connect Railway to the repo
3. Railway auto-detects `docker-compose.yml`
4. Set environment variables in Railway dashboard:
   - `ANTHROPIC_API_KEY`
   - `TELEGRAM_TOKEN`
   - `POSTGRES_PASSWORD`
   - `JWT_SECRET`
   - `PUBLIC_API_URL` (Railway provides a public URL per service)
5. Railway gives free HTTPS via its proxy (skip Caddy for Railway, use it only for local)
6. For local dev: `docker compose up --build`

**Note for Claude Code:** generate a `railway.toml` file that maps each service correctly. For Railway, each service in compose maps to a separate Railway service with its own public URL.

---

## Claude API Integration — Exact Implementation

```go
// internal/worker/claude.go

const anthropicURL = "https://api.anthropic.com/v1/messages"

type ClaudeRequest struct {
    Model     string    `json:"model"`
    MaxTokens int       `json:"max_tokens"`
    System    string    `json:"system"`
    Messages  []Message `json:"messages"`
}

type Message struct {
    Role    string `json:"role"`
    Content string `json:"content"`
}

func (c *ClaudeClient) call(system, user string, maxTokens int) (string, int, error) {
    body, _ := json.Marshal(ClaudeRequest{
        Model:     "claude-sonnet-4-5",  // use this exact model
        MaxTokens: maxTokens,
        System:    system,
        Messages:  []Message{{Role: "user", Content: user}},
    })

    req, _ := http.NewRequest("POST", anthropicURL, bytes.NewReader(body))
    req.Header.Set("x-api-key", c.apiKey)
    req.Header.Set("anthropic-version", "2023-06-01")
    req.Header.Set("content-type", "application/json")

    resp, err := c.http.Do(req)
    // parse resp, extract content[0].text and usage.input_tokens+output_tokens
    // return text, totalTokens, err
}

// Pass 1: scoring only — strictly JSON output
func (c *ClaudeClient) ScoreAttempt(answers []CompactAnswer) (*ScoreResult, int, error) {
    system := `You are a psychometric scoring engine for a leadership assessment.
Return ONLY valid JSON matching this exact schema — no explanation, no markdown:
{"scores":{"1":int,"2":int,"3":int,"4":int,"5":int,"6":int,"7":int,"8":int,"9":int,"10":int},"consistency":int,"pair_flags":[{"pair":int,"delta":int}]}
Scores are 0-100. Consistency is 0-100. pair_flags lists cross-pair question pairs with answer delta > 25.`

    user := buildScoringPrompt(answers) // compact JSON, ~400 tokens
    return c.call(system, user, 300)
}

// Pass 2: insights — only for flagged dimensions
func (c *ClaudeClient) GenerateInsights(flaggedDims []int, relevantQA []QuestionAnswer) (*InsightResult, int, error) {
    system := `You are an expert talent assessor for inVision U leadership program.
Return ONLY valid JSON — no markdown, no explanation:
{"red_flags":[{"dim":int,"severity":"low|medium|high","note":"string max 100 chars"}],"interview_recs":[{"dim":int,"question":"string","why":"string max 80 chars"}]}`

    user := buildInsightPrompt(flaggedDims, relevantQA)
    return c.call(system, user, 400)
}
```

---

## Question Parser — docx Parsing

```go
// internal/parser/docx.go
// Parse the provided questions.docx and extract structured question data.

// Expected docx format (based on the actual file):
// - Question number and technique tag in header row
// - Scenario text (bold)
// - Context text (italic, optional)
// - Options table: 4 rows, each with option text
// - "Измеряет:" footer with dimension info

// Use: github.com/unidoc/unioffice or extract docx as zip + parse XML directly
// Fallback: convert docx to plain text with go-docx, then regex parse

type ParsedQuestion struct {
    Number    int
    Technique string    // FC, RS, PB, FR, TF, DT
    Dimension int       // 1-10
    BodyRu    string
    ContextRu string
    Options   []Option
}

type Option struct {
    Label  string // A, B, C, D
    TextRu string
}

// After parsing, auto-translate to EN and KK using Claude:
// Use a single batch call: send all RU texts, get back EN+KK JSON
// Cache translations permanently in DB
```

---

## Build Order for Claude Code

Build in this exact order to avoid dependency issues:

1. **Database** — write all SQL migrations, run them
2. **Models** — Go structs matching the schema
3. **Store layer** — DB queries for each model (use `sqlx`, no ORM)
4. **Auth** — JWT middleware, register/login handlers
5. **Questions API** — CRUD + docx parser + auto-translate
6. **Attempts API** — create, answer, complete
7. **Analysis worker** — Redis Stream consumer + Claude two-pass logic
8. **PDF generation** — HTML template → PDF via chromedp or wkhtmltopdf
9. **Committee API** — candidates list + profile + PDF endpoint
10. **Admin API** — invites, upload, export, stats
11. **Telegram bot** — state machine + inline keyboard flow
12. **Next.js web** — in order: landing → test flow → dashboard → admin
13. **Docker Compose** — wire everything together
14. **Railway config** — `railway.toml` + env var documentation

---

## Key Constraints & Decisions

- **No ORM** — use raw SQL with `sqlx`. Queries must be explicit and readable.
- **No global state** — all state in PostgreSQL or Redis. Services are stateless.
- **Graceful shutdown** — all services handle SIGTERM: drain connections, finish in-flight jobs.
- **Error handling** — never panic in HTTP handlers. Return structured JSON errors: `{"error": "...", "code": "..."}`.
- **Migrations** — use `golang-migrate`. Never modify existing migration files.
- **Tests** — write at minimum: unit tests for scoring logic, integration test for attempt→analysis flow.
- **Secrets** — never hardcode. All config from env vars. Provide `.env.example` with all required keys documented.
- **Rate limiting** — Redis-based rate limiter on `/api/v1/attempts` (1 active attempt per user) and on Claude calls (respect Anthropic rate limits).
- **Resume support** — candidates can close browser/bot mid-test and continue. State persisted every 5 answers.
- **PDF** — generate server-side, stream to client. Cache generated PDFs in Redis for 1 hour (key: `pdf:{attempt_id}`).

---

## What "Done" Looks Like

A working demo where:
1. Admin creates invite links at `/admin`
2. Candidate opens link → completes test in browser OR via Telegram bot
3. After completion → Claude analyzes responses (< 30 seconds)
4. Committee opens `/dashboard` → sees candidate list with radar charts
5. Committee clicks candidate → full profile: 10-dimension radar, red flags, interview questions
6. Committee clicks "Download PDF" → gets formatted report
7. All text appears in correct language (ru/en/kk) based on user preference

---

## Files Provided With This Prompt

- `questions.docx` — the full question bank (100 questions, 10 dimensions)
  Parse this file first. Use it as the source of truth for all question content.
  The parsing logic should handle the table structure described in the docx skill notes.

---

## Final Notes for Claude Code

- Start with `README.md` that documents how to run everything locally with one command: `docker compose up --build`
- Use `make` targets: `make dev`, `make test`, `make migrate`, `make seed`
- Seed script should: create 1 admin user, load all questions from docx, create 5 sample invite links
- When in doubt about a design decision, choose the simpler option — this is a hackathon demo
- Commit-ready code: no TODOs, no dead code, no unused imports
