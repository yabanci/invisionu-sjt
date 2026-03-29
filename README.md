# inVision U — SJT Candidate Screening Platform

A situational judgement test (SJT) platform for candidate screening at inVision U. Candidates answer 100 situational questions ranked across 10 leadership dimensions. Claude AI scores responses, generates red flags, and produces interview recommendations. A Distance Traveled engine adjusts scores based on educational background to account for systemic inequality.

## Architecture

```
invisionu-sjt/
├── api/        Go 1.24 REST API (chi, PostgreSQL, Redis, Claude AI)
├── bot/        Go 1.24 Telegram bot (test delivery via chat)
├── web/        Next.js 14 frontend (candidate flow + committee dashboard)
└── docker-compose.yml
```

**Infrastructure:** PostgreSQL 16 (data) · Redis 7 (sessions, job queue, bot state)

**Scoring pipeline:**
1. Candidate completes test → answers saved to PostgreSQL
2. `POST /api/v1/attempts/:id/complete` enqueues a job on a Redis Stream
3. Worker picks it up, runs two Claude passes: dimension scoring + insight generation
4. Distance Traveled engine applies friction adjustment based on candidate background
5. Committee dashboard shows raw + adjusted scores side by side

**Roles:** `candidate` · `committee` · `admin`
**Auth:** JWT (access token 24 h + refresh token 30 d)

---

## Prerequisites

| Tool | Version |
|---|---|
| Docker + Docker Compose | 24+ |
| Go | 1.24+ (local dev only) |
| Node.js | 20+ (local dev only) |

---

## Quick Start (Docker)

```bash
# 1. Clone
git clone https://github.com/yabanci/invisionu-sjt.git
cd invisionu-sjt

# 2. Create env file
cp .env.example .env
# Edit .env — set ANTHROPIC_API_KEY and JWT_SECRET at minimum

# 3. Start (API + web + postgres + redis)
make dev-no-bot

# 4. Seed database (admin user + questions + 5 invite tokens)
make seed
```

App is now running:
- Web: http://localhost:3000
- API: http://localhost:8080
- Health check: http://localhost:8080/health

To also start the Telegram bot:

```bash
# Add TELEGRAM_TOKEN to .env, then:
make dev
```

---

## Environment Variables

Create `.env` in the project root (next to `docker-compose.yml`):

```env
# Required
ANTHROPIC_API_KEY=sk-ant-...
JWT_SECRET=some-random-string-at-least-32-characters

# Optional — defaults shown
POSTGRES_PASSWORD=changeme
PUBLIC_API_URL=http://localhost:8080
TELEGRAM_TOKEN=          # required only for the bot
```

### API service (`api/`)

| Variable | Default | Description |
|---|---|---|
| `DATABASE_URL` | — | PostgreSQL DSN |
| `REDIS_URL` | `redis://localhost:6379` | Redis URL |
| `JWT_SECRET` | — | HMAC secret for tokens |
| `ANTHROPIC_API_KEY` | — | Claude API key |
| `PORT` | `8080` | HTTP port |
| `JWT_EXPIRY_HOURS` | `24` | Access token lifetime |
| `JWT_REFRESH_DAYS` | `30` | Refresh token lifetime |

### Bot service (`bot/`)

| Variable | Default | Description |
|---|---|---|
| `TELEGRAM_TOKEN` | — | BotFather token |
| `API_URL` | `http://api:8080` | Internal API base URL |
| `REDIS_URL` | — | Redis URL (bot state) |

---

## Local Development (without Docker)

### API

```bash
cd api

# Copy env
cp .env.example .env   # or create manually

# Run (auto-migrates on startup)
go run .

# Migrate only
go run . migrate

# Seed admin + questions + invites
go run . seed

# Tests
go test ./...
```

### Bot

```bash
cd bot
go run .
```

### Web

```bash
cd web
npm install
npm run dev       # dev server at http://localhost:3000
npm run build     # production build
npm test          # Jest unit tests
```

---

## Database Migrations

Migrations live in `api/internal/db/migrations/` and run automatically on startup. They are tracked in a `schema_migrations` table and applied in filename order.

| File | Description |
|---|---|
| `001_init.sql` | Core tables: users, sessions, questions, attempts, answers, analyses, invites |
| `002_indexes.sql` | Performance indexes |
| `003_constraints.sql` | Unique constraints |
| `004_distance_traveled.sql` | Background profile + adjusted scoring columns |

To run migrations manually:

```bash
go run . migrate
# or via Docker
docker compose run --rm api ./api migrate
```

---

## API Reference

All routes are prefixed `/api/v1`. Protected routes require `Authorization: Bearer <token>`.

### Auth
| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/auth/register` | — | Register with email/password |
| POST | `/auth/register/telegram` | — | Register/login via Telegram |
| POST | `/auth/login` | — | Login, returns tokens |
| POST | `/auth/refresh` | — | Refresh access token |
| POST | `/auth/logout` | ✓ | Invalidate token |

### Candidate
| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/profile` | ✓ | Get own background profile |
| POST | `/profile` | ✓ | Submit background profile |
| GET | `/questions` | ✓ | List questions |
| POST | `/attempts` | ✓ | Start a new attempt |
| POST | `/attempts/:id/answers` | ✓ | Submit answers (batched) |
| POST | `/attempts/:id/complete` | ✓ | Complete attempt, trigger scoring |
| GET | `/analysis/:attempt_id` | ✓ | Poll analysis status + results |

### Committee / Admin
| Method | Path | Roles | Description |
|---|---|---|---|
| GET | `/candidates` | committee, admin | List all candidates |
| GET | `/candidates/:id` | committee, admin | Candidate profile + analysis |
| GET | `/candidates/:id/pdf` | committee, admin | Download text report |
| POST | `/admin/invites` | admin | Create invite links |
| GET | `/admin/invites` | admin | List invites |
| DELETE | `/admin/invites/:id` | admin | Delete invite |
| GET | `/admin/export/csv` | admin | Export all data as CSV |
| GET | `/admin/stats` | admin | Platform statistics |

---

## Distance Traveled

Candidates fill in a short background profile before the test (school name, city, home language). This is framed neutrally as "tell us about yourself."

The engine classifies the background into a **friction score** (0.0–1.0):

| Component | Weight |
|---|---|
| School type (elite / standard / rural) | 40% |
| Region (metro / city / town / rural) | 30% |
| Extracurricular access (derived from region) | 20% |
| Home language (trilingual → kazakh-only) | 10% |

**Adjustment formula:** `adjusted = raw + friction × 15 × (1 − raw/100)`

- Max boost: 15 points at friction=1.0, score=0
- A score of 100 is never adjusted
- The committee sees both raw (dashed) and adjusted (solid) on the same radar chart
- Candidates never see the adjustment or the friction score

---

## Seeded Accounts

After running `make seed`:

| Email | Password | Role |
|---|---|---|
| `admin@invisionu.kz` | `admin123` | admin |

Five invite tokens are printed to stdout — share them with candidates to register.

---

## Make Targets

```
make dev          # Start all services including Telegram bot
make dev-no-bot   # Start all services except Telegram bot
make test         # Run all tests (Go API + bot + frontend)
make seed         # Seed database (idempotent)
make lint         # go vet for api + bot
```

---

## Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go 1.24, chi router |
| Database | PostgreSQL 16 |
| Cache / Queue | Redis 7 |
| AI Scoring | Anthropic Claude (claude-sonnet-4-5) |
| Frontend | Next.js 14, Tailwind CSS, Recharts |
| Bot | go-telegram-bot-api v5 |
| Auth | JWT (HMAC-SHA256) |
| Container | Docker + Docker Compose |
