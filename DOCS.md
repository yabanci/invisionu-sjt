# Project Documentation — inVision U SJT

## What Is This

**inVision U SJT** is a candidate screening platform for the inVision U leadership program. It administers a 100-question Situational Judgment Test (SJT), scores responses using Claude AI across 10 leadership dimensions, and adjusts scores based on candidates' educational and socioeconomic backgrounds via a **Distance Traveled engine** — an equity mechanism that accounts for systemic inequality in access to resources.

The platform supports two delivery channels (web and Telegram) and three languages (Russian, Kazakh, English). Committee members review candidates through a dashboard showing raw and equity-adjusted scores side by side, with AI-generated red flags and interview question recommendations.

---

## Core Concepts

### Situational Judgment Test (SJT)

Each question presents a workplace scenario with 4 possible responses. Candidates rank all 4 from most to least appropriate (not multiple choice — every option must be placed). This ranking format is more discriminating than selection alone.

There are 100 questions mapped to **10 leadership dimensions**:

| # | Dimension | Code | Example |
|---|---|---|---|
| 1 | Functional Competence | FC | Domain expertise under pressure |
| 2 | Results & Standards | RS | Driving outcomes, quality ownership |
| 3 | Communication Skills | CS | Clarity, listening, persuasion |
| 4 | Teamwork | TS | Collaboration, peer support |
| 5 | Adaptability & Change | AC | Handling ambiguity, pivoting |
| 6 | Self-Confidence | SC | Assertiveness, initiative |
| 7 | Problem Solving | PC | Analytical thinking |
| 8 | Values & Integrity | VC | Ethics, fairness |
| 9 | Interpersonal Skills | IC | Empathy, relationship management |
| 10 | Emotional Control | EC | Composure under stress |

Each question carries a **technique weight** (1.0–1.3) that amplifies the scoring signal for that dimension.

### Distance Traveled (Equity Adjustment)

Not all candidates had equal access to resources that develop leadership qualities. A rural-school graduate who scores 65 has arguably demonstrated more relative potential than a graduate of an elite private school who scores 65.

The engine computes a **friction score** (0.0–1.0) from the candidate's background:

| Component | Weight | Values |
|---|---|---|
| School type | 40% | elite=0.0, standard=0.5, rural=1.0 |
| Region type | 30% | metro=0.0, city=0.3, town=0.7, rural=1.0 |
| Extracurricular access | 20% | derived from region |
| Home language | 10% | trilingual=0.0, bilingual=0.3, russian_only=0.6, kazakh_only=1.0 |

Adjusted score: `adjusted = raw + friction × 15 × (1 − raw/100)`

The maximum boost is +15 points (friction=1.0, raw=0). A perfect score is never adjusted. The committee sees both values; candidates never see the adjustment.

### Scoring Pipeline

Scoring is **asynchronous**. When a candidate submits the test, a job is pushed to a Redis Stream. A background worker:

1. Calls Claude with all 100 answers in a compact format → dimension scores (0–100) + consistency rating
2. If any dimension scores < 60, calls Claude again → red flags (severity: low/medium/high) + interview recommendations
3. Loads the candidate's background profile and applies the Distance Traveled adjustment
4. Saves everything to the `analyses` table

The frontend polls `GET /analysis/:attempt_id` until `status: complete`.

---

## User Roles

| Role | Access |
|---|---|
| `candidate` | Takes the test, views own results (if enabled) |
| `committee` | Reviews all candidates, sees radar charts, flags, interview recs |
| `admin` | All of the above + invite management, CSV export, platform stats |

Candidates register with an **invite token** (one-time, expiring). Admins create tokens via the dashboard or API.

---

## Services

### `api/` — Go REST API

Entry point: `api/main.go`

Responsibilities:
- HTTP routing (chi v5)
- JWT auth + role middleware
- All CRUD for users, attempts, answers, analyses
- Enqueues scoring jobs to Redis
- Background worker that consumes jobs and calls Claude
- Distance Traveled engine
- Migrations (auto-applied on startup)
- Seeding (admin user, questions, invite tokens)

Key packages:

| Package | Purpose |
|---|---|
| `handler/` | HTTP handlers for every route group |
| `store/` | All database queries (no ORM — raw `pgx`) |
| `worker/` | Redis Stream consumer + Claude integration |
| `distance/` | Friction calculator + score adjuster |
| `middleware/` | CORS, JWT extraction, role enforcement |
| `auth/` | Token generation and validation |
| `db/migrations/` | SQL migration files |

### `bot/` — Telegram Bot

Entry point: `bot/main.go`

Delivers the full 100-question test via Telegram chat. Uses a **Redis-backed FSM** keyed by `telegram_id` to persist state across messages (profiling → in_progress → paused → done). The bot is a thin client — it calls the same REST API as the web frontend.

### `web/` — Next.js Frontend

Entry point: `web/src/app/[locale]/`

Three major sections:
- **Candidate flow**: profile form → test (100 questions, ranking UI) → completion
- **Committee dashboard**: candidate list, radar chart (raw vs adjusted), red flags, interview recs
- **Admin panel**: invite creation, CSV export, stats

State: Zustand for local test progress, React Query for server data.

---

## Development Guide

### Prerequisites

- Docker + Docker Compose 24+
- Go 1.24+ (for local API/bot dev)
- Node.js 20+ (for local web dev)
- An Anthropic API key

### Start Everything (Docker)

```bash
cp .env.example .env
# Set ANTHROPIC_API_KEY and JWT_SECRET in .env

make dev-no-bot   # API + web + PostgreSQL + Redis
make seed         # Creates admin@invisionu.kz / admin123 + 5 invite tokens
```

Web: http://localhost:3000 · API: http://localhost:8080

### Local Dev (no Docker)

```bash
# Terminal 1 — API
cd api && go run .

# Terminal 2 — Bot (optional)
cd bot && go run .

# Terminal 3 — Web
cd web && npm install && npm run dev
```

### Running Tests

```bash
make test           # all suites (Go API + bot + frontend Jest)

cd api && go test ./...
cd bot && go test ./...
cd web && npm test
```

### Linting

```bash
make lint           # go vet for api + bot
cd web && npm run lint
```

---

## Adding Questions

Questions live in `api/questions_seed.json`. Each question follows this shape:

```json
{
  "dimension": 3,
  "technique": "CS",
  "technique_weight": 1.2,
  "body_ru": "...",
  "body_kk": "...",
  "body_en": "...",
  "context_ru": "...",
  "context_kk": "...",
  "context_en": "...",
  "options": [
    { "label": "A", "text_ru": "...", "text_kk": "...", "text_en": "..." },
    { "label": "B", "text_ru": "...", "text_kk": "...", "text_en": "..." },
    { "label": "C", "text_ru": "...", "text_kk": "...", "text_en": "..." },
    { "label": "D", "text_ru": "...", "text_kk": "...", "text_en": "..." }
  ]
}
```

After editing the file, run `make seed` (idempotent — existing questions are not duplicated).

---

## Adding a New Language

1. Add translation files in `web/src/locales/<lang>/` (copy structure from `ru/`)
2. Add the locale to `web/src/i18n.ts` locales list
3. Add locale detection/routing in `web/src/middleware.ts`
4. Add `body_<lang>` / `context_<lang>` / `text_<lang>` fields to `questions_seed.json`
5. Add a migration to add the new columns to the `questions` table
6. Update the question handler in `api/internal/handler/question.go` to return the new locale fields

---

## Database Migrations

Migrations are in `api/internal/db/migrations/` and run automatically on API startup. They are tracked in `schema_migrations` and applied in filename order (idempotent).

To add a migration:
1. Create `005_<description>.sql` in the migrations directory
2. Write idempotent SQL (use `IF NOT EXISTS`, `DO $$ BEGIN ... EXCEPTION ... END $$`)
3. Restart the API or run `go run . migrate`

---

## Claude Integration

The worker in `api/internal/worker/worker.go` makes two calls to Claude:

**Pass 1 — Dimension Scoring**

- Model: `claude-sonnet-4-5`
- System prompt: instructs Claude to act as a psychometric scoring engine
- Input: compact JSON of all answers with technique weights
- Output: `{ "scores": {"1":int,...,"10":int}, "consistency":int, "pair_flags":[...] }`

**Pass 2 — Insights** (only when any dimension < 60)

- Input: question text for the low-scoring dimensions + Pass 1 output
- Output: `{ "red_flags": [{dim, severity, note}], "interview_recs": [{dim, question}] }`

To change the model, update the constant in `worker.go`. To adjust prompts, see `pass1Prompt()` and `pass2Prompt()` functions in that file.

---

## Improvement Opportunities

### Short-term

- **Email delivery**: Send invite tokens by email instead of printing to stdout. Add `POST /admin/invites/send` with SMTP integration.
- **Candidate results page**: Allow candidates to view their own (non-adjusted) scores after the committee review period closes.
- **Webhook instead of polling**: Replace client-side polling of `/analysis/:id` with a WebSocket or SSE stream from the API.
- **Rate limiting**: Add per-IP and per-user rate limiting middleware to protect the scoring pipeline from abuse.
- **Structured logging**: Replace `fmt.Println` / `log.Printf` with a structured logger (e.g., `slog` or `zerolog`).

### Medium-term

- **Calibration tooling**: Build a committee-facing view to compare score distributions across cohorts and flag outliers.
- **Question versioning**: Support multiple question sets (seasons/cohorts) without losing historical data.
- **Attempt review**: Let committee members annotate candidates with notes tied to specific dimensions.
- **Retry + dead-letter queue**: If Claude scoring fails, retry with exponential backoff; after N failures, move to a dead-letter stream and alert.
- **Audit log**: Track every committee action (viewed, shortlisted, rejected) for accountability.

### Architecture

- **Separate worker service**: Move the Redis Stream consumer out of the API binary into its own service so it can scale independently and be restarted without downtime.
- **Read replicas**: Add a PostgreSQL read replica for committee/admin queries to avoid contention with write-heavy scoring inserts.
- **OpenTelemetry**: Add tracing across API → worker → Claude to surface latency bottlenecks.
- **Feature flags**: Use a simple config table or environment-gated flags to control Distance Traveled adjustment rollout per cohort.

### Distance Traveled Engine

- **Richer classification**: The current school/region classifier uses keyword matching (`NIS`, `BIL`, etc.). A lookup table of schools with known classifications would be more accurate and easier to maintain (`api/internal/distance/classifier.go`).
- **Manual override**: Let admin set `school_type` and `region_type` for edge cases the classifier misidentifies.
- **Transparency report**: Generate a per-cohort breakdown of friction score distributions for program leadership.

---

## Environment Variables Reference

| Variable | Required | Default | Description |
|---|---|---|---|
| `ANTHROPIC_API_KEY` | Yes | — | Claude API key |
| `JWT_SECRET` | Yes | — | HMAC secret (≥32 chars) |
| `POSTGRES_PASSWORD` | No | `changeme` | PostgreSQL password |
| `DATABASE_URL` | No | auto | Full PostgreSQL DSN |
| `REDIS_URL` | No | `redis://localhost:6379` | Redis connection |
| `PORT` | No | `8080` | API HTTP port |
| `JWT_EXPIRY_HOURS` | No | `24` | Access token lifetime |
| `JWT_REFRESH_DAYS` | No | `30` | Refresh token lifetime |
| `PUBLIC_API_URL` | No | `http://localhost:8080` | URL web frontend uses |
| `TELEGRAM_TOKEN` | Bot only | — | BotFather token |
| `API_URL` | Bot only | `http://api:8080` | Internal API URL for bot |

---

## Seeded Data

After `make seed`:

| Email | Password | Role |
|---|---|---|
| `admin@invisionu.kz` | `admin123` | admin |

Five invite tokens are printed to stdout. Use them to register candidate accounts via the web frontend or Telegram bot.
