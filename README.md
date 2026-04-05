# inVision U — AI-Powered Candidate Assessment Platform

## Live App

**https://web-production-6f377.up.railway.app**

### Login Credentials

| Role | Email | Password |
|------|-------|----------|
| **Committee** | `committee@invisionu.kz` | `Committee1` |
| **Admin** | `admin@invisionu.kz` | `Admin1234` |
| **Candidate** | `aisha@example.com` | `Demo1234` |
| **Candidate** | `madina@example.com` | `Demo1234` |
| **Candidate** | `daulet@example.com` | `Demo1234` |

All 10 demo candidates use password `Demo1234`. Full list: aisha, daulet, madina, arman, dana, nursultan, zarina, timur, aigerim, bekzat `@example.com`.

---

## What It Does

A three-layer assessment platform for university admissions that measures **leadership potential** — not just academic performance.

1. **100 Situational Judgment Scenarios** across 10 leadership dimensions, scored deterministically against validated answer keys
2. **5 Reflective Essays** scored by AI on 4 rubrics (Critical Thinking, Argumentation, Self-Reflection, Specificity)
3. **Distance Traveled Algorithm** that adjusts scores for educational context — a student from a rural school who scores 65 may have overcome more barriers than one from NIS who scores 80

### 10 Leadership Dimensions

Challenge Injustice · Growth Mindset · Community Impact · Teamwork · Initiative · Integrity · Resilience · Leadership w/o Status · Interdisciplinary Thinking · Access & Equity

---

## Key Features

- **Deterministic SJT Scoring** — each question has a validated answer key. Same answers = same score. No AI guessing.
- **Distance Traveled** — research-backed weights: school quality 40%, geography 35%, infrastructure 25%. Max 15-point adjustment. Sources: PISA 2022, Central Asia Program, Sutton Trust.
- **AI Recommendation** — Accept / Waitlist / Reject with full narrative explanation for each candidate
- **Growth Trajectory** — detects hidden talent through essay-vs-SJT gaps and contextual signals
- **Behavioral Profiling** — ranking patterns reveal decision-making styles
- **Scoring Transparency** — "How Scores Are Calculated" section shows exact formulas on each candidate profile
- **7 AI Providers** with automatic failover (Groq, Gemini, Cerebras, OpenRouter, Anthropic, OpenAI, Together)
- **Multi-language** — English, Kazakh, Russian
- **Telegram Bot** — same assessment via Telegram chat

## Scoring Methodology

### SJT (Deterministic — 0 AI tokens)
```
match = 3 - |candidate_rank - ideal_rank|   per option
question_score = sum(matches) / max_possible × 100
dimension_score = weighted_avg(question_scores)   FC=1.2×, RS=1.3×, PB=1.1×
```

### Distance Traveled (PISA 2022 / Central Asia Program)
```
friction = school_quality × 0.40 + geography × 0.35 + infrastructure × 0.25
adjusted = raw + friction × 15 × (1 - raw/100)
```

### AI Composite Score
```
composite = adjusted_avg × 0.45 + essay × 0.30 + consistency × 0.15 + distance_bonus
```

---

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.25, chi, PostgreSQL 16, Redis 7 |
| Frontend | Next.js 14, TypeScript, Tailwind CSS, Recharts |
| AI | 7 providers with automatic failover |
| Bot | Go Telegram bot |
| Security | JWT, rate limiting, IDOR protection, security headers |
| Testing | 200+ backend, 97 frontend, 71-check QA automation |
| Deploy | Railway (Postgres, Redis, API, Web) |

## Local Development

```bash
cp example.env .env
docker compose up --build -d
docker compose exec api /app/api demo
```

Open http://localhost:3000

## API Base URL

`https://api-production-f147.up.railway.app`

Health: https://api-production-f147.up.railway.app/health
