# Архитектура — платформа inVision U SJT

## Обзор системы

```mermaid
graph LR
    WEB[Next.js 14] -->|REST| API[Go API]
    BOT[Telegram Bot] -->|REST| API

    API -->|чтение / запись| PG[(PostgreSQL 16)]
    API -->|постановка задачи| REDIS[(Redis 7)]

    REDIS -->|обработка задачи| WORKER[Фоновый Worker]
    WORKER -->|чтение ответов| PG
    WORKER -->|сохранение анализа| PG

    WORKER -->|оценка| AI

    subgraph AI[AI Provider]
        ANTHROPIC[Anthropic Claude]
        OPENAI[OpenAI GPT]
    end
```

---

## Конвейер оценивания

```mermaid
flowchart TD
    A([Кандидат завершает тест\nPOST /attempts/:id/complete]) --> B[Задача отправлена в\nRedis Stream]
    B --> C[Worker забирает задачу]
    C --> D["Проход 1 — Claude\nВход: 100 ответов + веса техник\nВыход: баллы по измерениям 1–10,\nconsistency, pair_flags"]
    D --> E{Есть измерение\nс баллом < 60?}

    E -->|Да| F["Проход 2 — Claude\nВход: текст вопросов по слабым измерениям\nВыход: red_flags, interview_recs"]
    E -->|Нет| G["red_flags = []\ninterview_recs = []"]

    F --> H[Объединение результатов]
    G --> H

    H --> I["Проход 3 — Claude (если есть эссе)\nВход: вопросы эссе + ответы\nВыход: баллы по каждому эссе\n(critical_thinking, argumentation,\nself_reflection, specificity)"]
    I --> J["Distance Traveled Engine\nЗагрузка профиля кандидата\nРасчёт friction score 0.0–1.0\nadjusted = raw + friction × 15 × (1 − raw/100)"]
    J --> K[(Сохранение в таблицу analyses\nсырые баллы · скорректированные баллы\nfriction breakdown · red flags\ninterview recs · essay scores · tokens used)]
    K --> L([Комиссия запрашивает\nGET /analysis/:attempt_id\n→ radar chart, flags, recs, essay scores])
```

---

## Схема базы данных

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
        float friction_score
        bool profile_completed
    }

    questions {
        uuid id PK
        int dimension "1–10"
        string technique "FC|RS|CS|TS|AC|SC|PC|VC|IC|EC"
        text body
        text context
        jsonb options
    }

    essay_questions {
        uuid id PK
        int number
        text body
        int dimension
        bool active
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

    essay_answers {
        uuid id PK
        uuid attempt_id FK
        uuid essay_question_id FK
        text response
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
        jsonb essay_scores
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

    users ||--o{ attempts : "проходит"
    users ||--o{ sessions : "имеет"
    attempts ||--o{ answers : "содержит"
    attempts ||--o{ essay_answers : "содержит"
    attempts ||--o| analyses : "оценивается в"
    questions ||--o{ answers : "отвечается в"
    essay_questions ||--o{ essay_answers : "отвечается в"
    users ||--o{ invites : "создаёт"
```

---

## Поток запросов (веб-кандидат)

```mermaid
sequenceDiagram
    participant Browser as Браузер
    participant NextJS as Next.js
    participant API as Go API
    participant DB as PostgreSQL
    participant Redis

    Browser->>NextJS: GET /en/login
    NextJS-->>Browser: страница входа

    Browser->>API: POST /auth/login
    API->>DB: SELECT user
    DB-->>API: запись пользователя
    API->>DB: INSERT session
    API-->>Browser: access_token + refresh_token

    Browser->>API: POST /profile (school, city, language)
    API->>DB: UPDATE users (поля профиля)

    Browser->>API: POST /attempts
    API->>DB: INSERT attempt
    API-->>Browser: attempt_id

    Browser->>API: POST /attempts/:id/answers (100 ранжирований)
    API->>DB: INSERT answers

    Browser->>API: POST /attempts/:id/essays (5 ответов на эссе)
    API->>DB: INSERT essay_answers

    Browser->>API: POST /attempts/:id/complete
    API->>Redis: XADD analysis:queue
    API-->>Browser: 202 Accepted

    loop Опрос до завершения
        Browser->>API: GET /analysis/:attempt_id
        API-->>Browser: {status: pending}
    end

    Note over API,Redis: Worker обрабатывает задачу (Проход 1 + 2 + 3 через Claude)

    Browser->>API: GET /analysis/:attempt_id
    API->>DB: SELECT analyses
    API-->>Browser: scores + adjusted + flags + recs + essay_scores
```

---

## Машина состояний Telegram-бота

```mermaid
stateDiagram-v2
    [*] --> Профилирование : /start

    Профилирование --> SJT : профиль заполнен

    SJT --> Пауза : /pause
    SJT --> Эссе : ответ на Q100

    Пауза --> SJT : /resume
    Пауза --> [*] : /cancel

    Эссе --> Завершено : все эссе отвечены

    Завершено --> [*]

    note right of Профилирование
        Бот спрашивает: название школы,
        город, домашний язык
    end note

    note right of SJT
        Один вопрос за сообщение.
        Состояние в Redis по telegram_id.
        Всего 100 вопросов.
    end note

    note right of Эссе
        5 вопросов эссе.
        Кандидат вводит свободный
        текст ответа на каждый вопрос.
    end note

    note right of Пауза
        Кандидат может закрыть Telegram
        и продолжить позже.
    end note
```

---

## Distance Traveled: Friction Score

```mermaid
flowchart LR
    subgraph Input["Профиль кандидата"]
        A["school_name\nнапр. НИШ Алматы"]
        B["city\nнапр. Алматы"]
    end

    subgraph Classification["Автоклассификация"]
        D["school_type\nelite=0.0 / standard=0.5 / rural=1.0"]
        E["region_type\nmetro=0.0 / city=0.3 / town=0.7 / rural=1.0"]
        F["extracurricular\nвыводится из региона"]
    end

    subgraph Formula["Friction Score (0.0 – 1.0)"]
        H["school × 0.45\n+ region × 0.33\n+ extra  × 0.22"]
    end

    subgraph Output["Корректировка баллов"]
        I["adjusted = raw + friction × 15 × (1 − raw/100)\n\nМакс. бонус: +15 баллов при friction=1.0, raw=0\nБалл 100 не корректируется"]
    end

    A --> D
    B --> E
    B --> F

    D --> H
    E --> H
    F --> H

    H --> I
```

---

## Поток аутентификации

```mermaid
flowchart TD
    A([POST /auth/login]) --> B[Проверка пароля\nbcrypt compare]
    B --> C[Генерация access token\nJWT HMAC-SHA256, 24ч]
    C --> D[Генерация refresh token\n30д, хранится в таблице sessions]
    D --> E([Возврат обоих токенов клиенту])

    F([Защищённый запрос\nAuthorization: Bearer token]) --> G[Middleware: разбор JWT]
    G --> H{Токен валиден?}
    H -->|Нет| I([401 Unauthorized])
    H -->|Да| J[Извлечение user_id + role\nустановка в контекст запроса]
    J --> K{Проверка роли\nдля данного маршрута}
    K -->|Разрешено| L([Handler выполняется])
    K -->|Запрещено| M([403 Forbidden])
```
