# Architecture — inVision U SJT Platform

## System Overview

```mermaid
graph TD
    subgraph Clients
        WEB["Next.js 14\n(web/)"]
        BOT["Telegram Bot\n(bot/)"]
    end

    subgraph API["API Layer (api/)"]
        ROUTER["chi router\n→ middleware (JWT · CORS · RoleCheck)\n→ handlers"]
    end

    subgraph Infra["Infrastructure"]
        PG["PostgreSQL 16"]
        REDIS["Redis 7"]
    end

    subgraph AILayer["AI Layer (internal/ai/)"]
        AIPROVIDER["ai.Provider interface"]
        ANTHROPIC["anthropicProvider\n(claude-sonnet-4-5)"]
        OPENAI["openaiProvider\n(gpt-4o)"]
    end

    WORKER["Background Worker\n(goroutine)"]

    WEB -->|HTTP/REST| ROUTER
    BOT -->|HTTP/REST| ROUTER

    ROUTER -->|read/write| PG
    ROUTER -->|XADD job| REDIS

    REDIS -->|XREAD consumer group| WORKER
    WORKER -->|read answers| PG
    WORKER -->|Complete(system, user, maxTokens)| AIPROVIDER
    AIPROVIDER -->|AI_PROVIDER=anthropic| ANTHROPIC
    AIPROVIDER -->|AI_PROVIDER=openai| OPENAI
    WORKER -->|save analysis| PG
```

---

## Scoring Pipeline

```mermaid
flowchart TD
    A([Candidate submits test\nPOST /attempts/:id/complete]) --> B[Job pushed to\nRedis Stream]
    B --> C[Worker picks up job]
    C --> D["Pass 1 — Claude\nInput: 100 answers + technique weights\nOutput: dimension scores 1–10,\nconsistency, pair_flags"]
    D --> E{Any dimension\nscore < 60?}

    E -->|Yes| F["Pass 2 — Claude\nInput: question text for low-scoring dims\nOutput: red_flags, interview_recs"]
    E -->|No| G["red_flags = []\ninterview_recs = []"]

    F --> H[Merge results]
    G --> H

    H --> I["Distance Traveled Engine\nLoad candidate background profile\nCalculate friction score 0.0–1.0\nadjusted = raw + friction × 15 × (1 − raw/100)"]
    I --> J[(Save to analyses table\nraw scores · adjusted scores\nfriction breakdown · red flags\ninterview recs · tokens used)]
    J --> K([Committee polls\nGET /analysis/:attempt_id\n→ radar chart, flags, recs])
```

---

## Database Schema

```mermaid
erDiagram
    users {
        uuid id PK
        string email
        string password_hash
        string telegram_id
        enum role "candidate|committee|admin"
        string locale
        string school_name
        enum school_type "elite|standard|rural"
        string city
        enum region_type "metro|city|town|rural"
        enum home_language "trilingual|bilingual|russian_only|kazakh_only"
        float friction_score
        bool profile_completed
    }

    questions {
        uuid id PK
        int dimension "1–10"
        string technique "FC|RS|CS|TS|AC|SC|PC|VC|IC|EC"
        float technique_weight
        text body_ru
        text body_kk
        text body_en
        jsonb options
    }

    attempts {
        uuid id PK
        uuid user_id FK
        enum channel "web|telegram"
        string locale
        timestamp started_at
        timestamp completed_at
    }

    answers {
        uuid id PK
        uuid attempt_id FK
        uuid question_id FK
        jsonb ranking "optionLabel → rank"
    }

    analyses {
        uuid id PK
        uuid attempt_id FK
        jsonb dimension_scores
        jsonb adjusted_scores
        float friction_score
        jsonb friction_breakdown
        jsonb red_flags
        jsonb interview_recs
        int consistency
        int tokens_used
    }

    invites {
        uuid id PK
        string token
        uuid created_by FK
        uuid used_by FK
        timestamp expires_at
    }

    sessions {
        uuid id PK
        uuid user_id FK
        string token
        string refresh_token
        timestamp expires_at
    }

    users ||--o{ attempts : "takes"
    users ||--o{ sessions : "has"
    attempts ||--o{ answers : "contains"
    attempts ||--o| analyses : "scored in"
    questions ||--o{ answers : "answered in"
    users ||--o{ invites : "creates"
```

---

## Request Flow (Web Candidate)

```mermaid
sequenceDiagram
    participant Browser
    participant NextJS as Next.js
    participant API as Go API
    participant DB as PostgreSQL
    participant Redis

    Browser->>NextJS: GET /ru/login
    NextJS-->>Browser: login page

    Browser->>API: POST /auth/login
    API->>DB: SELECT user
    DB-->>API: user row
    API->>DB: INSERT session
    API-->>Browser: access_token + refresh_token

    Browser->>API: POST /profile (school, city, language)
    API->>DB: UPDATE users (background fields)

    Browser->>API: POST /attempts
    API->>DB: INSERT attempt
    API-->>Browser: attempt_id

    Browser->>API: POST /attempts/:id/answers (100 rankings)
    API->>DB: INSERT answers

    Browser->>API: POST /attempts/:id/complete
    API->>Redis: XADD analysis:queue
    API-->>Browser: 202 Accepted

    loop Poll until complete
        Browser->>API: GET /analysis/:attempt_id
        API-->>Browser: {status: pending}
    end

    Note over API,Redis: Worker processes job asynchronously (Claude scoring)

    Browser->>API: GET /analysis/:attempt_id
    API->>DB: SELECT analyses
    API-->>Browser: scores + adjusted + flags + recs
```

---

## Telegram Bot State Machine

```mermaid
flowchart TD
    START(( )) -->|"/start"| profiling

    profiling["**profiling**
    Collecting background info:
    school → city → home language"]

    profiling -->|"still collecting"| profiling
    profiling -->|"profile saved + attempt created"| in_progress

    in_progress["**in_progress**
    Answering questions one by one.
    Auto-advances when all 4 options ranked.
    State saved in Redis by telegram_id"]

    in_progress -->|"Q answered"| in_progress
    in_progress -->|"/pause"| paused
    in_progress -->|"Q100 done, test submitted"| done

    paused["**paused**
    Test on hold.
    Candidate can close Telegram."]

    paused -->|"/resume"| in_progress
    paused -->|"/cancel"| END(( ))

    done["**done**
    Completion message shown.
    Scoring runs async in background."]

    done --> END2(( ))
```

---

## Distance Traveled: Friction Score

```mermaid
flowchart LR
    subgraph Input["Candidate Background"]
        A["school_name\ne.g. НИШ Алматы"]
        B["city\ne.g. Алматы"]
        C["home_language\ne.g. kazakh_only"]
    end

    subgraph Classification["Auto-Classification"]
        D["school_type\nelite=0.0 / standard=0.5 / rural=1.0"]
        E["region_type\nmetro=0.0 / city=0.3 / town=0.7 / rural=1.0"]
        F["extracurricular\nderived from region"]
        G["language\ntrilingual=0.0 / bilingual=0.3\nrussian_only=0.6 / kazakh_only=1.0"]
    end

    subgraph Formula["Friction Score (0.0 – 1.0)"]
        H["school × 0.40\n+ region × 0.30\n+ extra  × 0.20\n+ lang   × 0.10"]
    end

    subgraph Output["Score Adjustment"]
        I["adjusted = raw + friction × 15 × (1 − raw/100)\n\nMax boost: +15 pts at friction=1.0, raw=0\nScore of 100 is never adjusted"]
    end

    A --> D
    B --> E
    B --> F
    C --> G

    D --> H
    E --> H
    F --> H
    G --> H

    H --> I
```

---

## Auth Flow

```mermaid
flowchart TD
    A([POST /auth/login]) --> B[Verify password\nbcrypt compare]
    B --> C[Generate access token\nJWT HMAC-SHA256, 24h]
    C --> D[Generate refresh token\n30d, stored in sessions table]
    D --> E([Return both tokens to client])

    F([Protected request\nAuthorization: Bearer token]) --> G[Middleware: parse JWT]
    G --> H{Token valid?}
    H -->|No| I([401 Unauthorized])
    H -->|Yes| J[Extract user_id + role\nset in request context]
    J --> K{Role check\nfor this route}
    K -->|Allowed| L([Handler executes])
    K -->|Denied| M([403 Forbidden])
```
