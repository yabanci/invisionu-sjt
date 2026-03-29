# Architecture — inVision U SJT Platform

## System Overview

```
┌─────────────────────────────────────────────────────────────────────┐
│                          Client Layer                               │
│                                                                     │
│   ┌─────────────────────────┐      ┌──────────────────────────┐     │
│   │   Next.js 14 (web/)     │      │  Telegram Bot (bot/)     │     │
│   │                         │      │                          │     │
│   │  /[locale]/             │      │  go-telegram-bot-api     │     │
│   │    login                │      │  Redis FSM state         │     │
│   │    test          ◄──────┼──────┼── same REST API          │     │
│   │    dashboard            │      │                          │     │
│   │    admin                │      └──────────────────────────┘     │
│   │                         │                    │                  │
│   │  Zustand + React Query  │                    │                  │
│   └──────────┬──────────────┘                    │                  │
└──────────────┼───────────────────────────────────┼──────────────────┘
               │  HTTP/REST                        │  HTTP/REST
               ▼                                   ▼
┌─────────────────────────────────────────────────────────────────────┐
│                        API Layer  (api/)                            │
│                                                                     │
│  chi router → middleware (CORS · JWT · RoleCheck) → handlers        │
│                                                                     │
│  /auth/*         /profile         /questions                        │
│  /attempts/*     /analysis/*      /candidates/*                     │
│  /admin/*        /health                                            │
│                                                                     │
│  stores (PostgreSQL) ←────────────────────────────────────────┐     │
│  auth (JWT HMAC-SHA256)                                       │     │
│  distance (friction engine)                                   │     │
└──────────────────────────────────┬──────────────────────────────────┘
                                   │
               ┌───────────────────┼─────────────────────┐
               │                   │                     │
               ▼                   ▼                     ▼
┌──────────────────┐  ┌────────────────────┐  ┌──────────────────────┐
│  PostgreSQL 16   │  │    Redis 7         │  │  Anthropic Claude    │
│                  │  │                    │  │  (claude-sonnet-4-5) │
│  users           │  │  Sessions          │  │                      │
│  questions       │  │  Redis Streams:    │  │  Pass 1: dimension   │
│  attempts        │  │   analysis:queue   │  │  scoring (0–100)     │
│  answers         │  │  Bot FSM state     │  │                      │
│  analyses        │  │  (per telegram_id) │  │  Pass 2: red flags + │
│  invites         │  │                    │  │  interview recs      │
│  sessions        │  └────────┬───────────┘  │  (only if dim < 60)  │
│  schema_mig...   │           │              └──────────┬───────────┘
└──────────────────┘           │                         │
                               ▼                         │
               ┌────────────────────────────────────┐    │
               │      Background Worker (api/)      │    │
               │                                    │◄───┘
               │  Consumes: analysis:queue stream   │
               │  Consumer group: workers           │
               │                                    │
               │  1. Load answers from PostgreSQL   │
               │  2. Call Claude Pass 1 (scoring)   │
               │  3. Call Claude Pass 2 (insights)  │
               │  4. Apply Distance Traveled adj.   │
               │  5. Persist analysis to DB         │
               └────────────────────────────────────┘
```

---

## Scoring Pipeline (detailed)

```
Candidate fills profile                   POST /profile
(school, city, language)                       │
                                               │ stored in users table
                                               ▼
Candidate takes test                   POST /attempts/:id/answers
(100 questions × ranking)                      │
                                               │ stored in answers table
                                               ▼
Candidate submits test                 POST /attempts/:id/complete
                                               │
                                               │ XADD → Redis Stream
                                               │ analysis:queue
                                               ▼
                                    ┌──────────────────────┐
                                    │   Redis Consumer     │
                                    │   (worker goroutine) │
                                    └──────────┬───────────┘
                                               │
                              ┌────────────────┴──────────────────┐
                              │                                   │
                              ▼                                   │
                     Pass 1: Claude                               │
                     ─────────────                               │
                     Input:  answers JSON                        │
                             technique weights                   │
                     Output: { scores: {1..10},                 │
                               consistency: int,                │
                               pair_flags: [...] }              │
                              │                                   │
                     any dim < 60?                               │
                     ─────────────                               │
                         yes │              no ─────────────────►│
                             ▼                                   │
                     Pass 2: Claude                              │
                     ─────────────                              │
                     Input:  question text for low dims         │
                     Output: { red_flags: [...],               │
                               interview_recs: [...] }         │
                              │                                  │
                              └──────────────────►──────────────┘
                                                  │
                                                  ▼
                                    Distance Traveled Engine
                                    ────────────────────────
                                    friction = Σ (component × weight)

                                    Components:
                                    ┌─────────────────────────────┐
                                    │ School type      × 0.40     │
                                    │ Region type      × 0.30     │
                                    │ Extracurricular  × 0.20     │
                                    │ Home language    × 0.10     │
                                    └─────────────────────────────┘

                                    adjusted[dim] =
                                      raw + friction × 15 × (1 − raw/100)
                                              │
                                              ▼
                                    INSERT into analyses
                                    (raw scores, adjusted scores,
                                     friction_breakdown, red_flags,
                                     interview_recs, tokens_used)
                                              │
                                              ▼
                                    Committee polls:
                                    GET /analysis/:attempt_id
                                    → radar chart (raw + adjusted)
```

---

## Database Schema

```
users
 ├── id (UUID)
 ├── email, password_hash
 ├── telegram_id, telegram_username
 ├── role (candidate | committee | admin)
 ├── locale (ru | kk | en)
 └── Distance Traveled profile:
     ├── school_name, school_type (elite|standard|rural)
     ├── city, region_type (metro|city|town|rural)
     ├── home_language (trilingual|bilingual|russian_only|kazakh_only)
     ├── friction_score (0.0–1.0)
     └── profile_completed (bool)

questions
 ├── id (UUID)
 ├── dimension (1–10)
 ├── technique (FC|RS|CS|TS|AC|SC|PC|VC|IC|EC)
 ├── technique_weight (float)
 ├── body_ru / body_kk / body_en
 ├── context_ru / context_kk / context_en
 └── options (JSONB: [{label, text_ru, text_kk, text_en}])

attempts
 ├── id (UUID)
 ├── user_id → users
 ├── channel (web | telegram)
 ├── locale
 ├── started_at, completed_at

answers
 ├── id (UUID)
 ├── attempt_id → attempts
 ├── question_id → questions
 └── ranking (JSONB: {optionLabel: rank})

analyses
 ├── id (UUID)
 ├── attempt_id → attempts
 ├── dimension_scores (JSONB: {1..10: score})
 ├── adjusted_scores (JSONB: {1..10: score})
 ├── friction_score (float)
 ├── friction_breakdown (JSONB)
 ├── red_flags (JSONB: [{dim, severity, note}])
 ├── interview_recs (JSONB: [{dim, question}])
 ├── consistency (int 0–100)
 ├── tokens_used (int)
 └── raw_response (text)

invites
 ├── id (UUID)
 ├── token (string, unique)
 ├── created_by → users
 ├── used_by → users (nullable)
 └── expires_at

sessions
 ├── id (UUID)
 ├── user_id → users
 ├── token, refresh_token
 └── expires_at
```

---

## Request Flow (Web Candidate)

```
Browser                 Next.js             Go API           PostgreSQL / Redis
   │                      │                    │                     │
   │── GET /ru/login ────►│                    │                     │
   │◄── login page ───────│                    │                     │
   │                      │                    │                     │
   │── POST /api/auth ────►── POST /auth/login►│                     │
   │                      │                    │── SELECT users ───► │
   │                      │                    │◄── user row ─────── │
   │                      │                    │── INSERT session ──►│
   │◄── {access_token} ───│◄── tokens ─────────│                     │
   │                      │                    │                     │
   │── POST /profile ─────────────────────────►│                     │
   │                      │                    │── UPDATE users ───► │
   │                      │                    │                     │
   │── POST /attempts ────────────────────────►│                     │
   │◄── {attempt_id} ───────────────────────── │◄── INSERT attempt ─ │
   │                      │                    │                     │
   │── POST /answers ─────────────────────────►│                     │
   │                      │                    │── INSERT answers ──►│
   │                      │                    │                     │
   │── POST /complete ────────────────────────►│                     │
   │                      │                    │── XADD stream ────► │(Redis)
   │◄── 202 Accepted ───────────────────────── │                     │
   │                      │                    │                     │
   │ (polling)            │                    │   [Worker async]    │
   │── GET /analysis/:id ─────────────────────►│                     │
   │◄── {status: pending} ──────────────────── │                     │
   │                      │                    │   Claude API calls  │
   │── GET /analysis/:id ─────────────────────►│                     │
   │◄── {scores, flags, recs, adjusted} ───────│◄── SELECT analyses  ┘
```

---

## Authentication & Authorization

```
JWT Flow:
  Login ──► access_token (24h) + refresh_token (30d)
                │
                ▼
  Authorization: Bearer <access_token>
                │
                ▼
  Middleware extracts user_id + role from token
                │
          ┌─────┴──────┐
          │            │
          ▼            ▼
     /candidate    /admin/*
     routes        /committee
     (role=any)    (role check)
```

---

## Frontend Component Map

```
web/src/
├── app/[locale]/
│   ├── page.tsx              Landing page
│   ├── login/page.tsx        Auth form
│   ├── test/page.tsx         Candidate test (100 Qs, drag-rank)
│   ├── dashboard/page.tsx    Committee (radar, flags, recs)
│   └── admin/page.tsx        Admin (invites, CSV, stats)
│
├── components/
│   ├── RadarChart.tsx         Raw vs Adjusted radar (Recharts)
│   ├── QuestionCard.tsx       Question display + ranking UI
│   └── FlagBadge.tsx          Red flag severity badge
│
├── store/
│   └── useTestStore.ts        Zustand: answers, progress, locale
│
└── lib/
    ├── api.ts                 Axios client + interceptors
    └── utils.ts               Helpers
```

---

## Telegram Bot State Machine

```
/start
  │
  ▼
[profiling]
  ├── Ask: school name
  ├── Ask: city
  └── Ask: home language (keyboard)
        │
        ▼
   POST /profile
        │
        ▼
[in_progress]
  ├── Load 100 questions
  ├── Send Q[n] with 4×4 ranking grid
  ├── Advance on all 4 options ranked
  ├── /pause → [paused] (state in Redis)
  └── Q100 done → POST /complete → [done]
        │
        ▼
[done]
  └── Show completion message
```

---

## Distance Traveled: Score Adjustment

```
Background Input:
  school_name:     "НИШ Алматы"
  city:            "Алматы"
  home_language:   "kazakh_only"

Classification:
  school_type:     elite    → component = 0.0
  region_type:     metro    → component = 0.0
  extracurricular: metro    → component = 0.0
  language:        kz_only  → component = 1.0

Friction = 0.0×0.4 + 0.0×0.3 + 0.0×0.2 + 1.0×0.1 = 0.10

Adjustment per dimension (raw=65):
  adjusted = 65 + 0.10 × 15 × (1 − 65/100)
           = 65 + 1.5 × 0.35
           = 65 + 0.525
           ≈ 66

───────────────────────────────────────────────
Background Input (high friction):
  school_name:     "Школа №37 Кызылорда"
  city:            "Кызылорда"
  home_language:   "kazakh_only"

Classification:
  school_type:     rural    → 1.0
  region_type:     town     → 0.7
  extracurricular: town     → 0.7
  language:        kz_only  → 1.0

Friction = 1.0×0.4 + 0.7×0.3 + 0.7×0.2 + 1.0×0.1 = 0.96

Adjustment per dimension (raw=65):
  adjusted = 65 + 0.96 × 15 × (1 − 65/100)
           = 65 + 14.4 × 0.35
           = 65 + 5.04
           ≈ 70
```
