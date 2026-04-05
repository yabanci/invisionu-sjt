# Demo Script / Сценарий демо — inVision U (5 минут)

---

## 0:00–0:30 — Зацепка / Hook

**[Показать: слайд презентации "Проблема" или landing page]**

> **RU:** «Представьте: у вас 1 000 заявок на стипендию. На каждую — 40 минут. Это 667 часов ручной работы. Комиссия из пяти человек будет читать заявки три недели без перерыва. А теперь представьте, что всё это можно обработать за 2 минуты — причём справедливее, чем вручную. Давайте покажу.»

> **EN:** "Imagine: you have 1,000 scholarship applications. 40 minutes each. That's 667 hours of manual work. A five-person committee would spend three weeks reading non-stop. Now imagine processing all of that in 2 minutes — and more fairly than by hand. Let me show you."

**Действие / Action:** Открыть браузер на `http://localhost:3000` (landing page).

---

## 0:30–1:30 — Опыт кандидата / Candidate Experience

**[Показать: страница логина]**

> **RU:** «Начнём с того, что видит кандидат. Заходим как Аиша — это студентка НИШ из Алматы.»

> **EN:** "Let's start with what the candidate sees. We'll log in as Aisha — she's a NIS student from Almaty."

**Действие / Action:** Перейти на `http://localhost:3000/login`. Ввести:
- Email: `aisha@example.com`
- Пароль: `Demo1234`
- Нажать «Войти»

**[Показать: портал кандидата со шагами]**

> **RU:** «Кандидат видит свой путь: ситуационный тест, потом эссе. Всё структурировано, понятно. Давайте заглянем в тест.»

> **EN:** "The candidate sees their journey: situational test, then essays. Everything is structured and clear. Let's look at the test."

**Действие / Action:** Нажать «Начать тест» / «Start Test».

**[Показать: 1-2 вопроса SJT]**

> **RU:** «Вот типичный сценарий. Представьте: вы работаете в команде, и один участник не выполняет свою часть. Четыре варианта — кандидат ранжирует их от лучшего к худшему. Нет "правильного" ответа в привычном смысле. Мы измеряем суждение, а не знания. 100 таких сценариев, 10 измерений лидерства — командная работа, стойкость, инициативность и так далее.»

> **EN:** "Here's a typical scenario. Imagine: you're working in a team and one member isn't pulling their weight. Four options — the candidate ranks them best to worst. There's no 'right answer' in the traditional sense. We measure judgment, not knowledge. 100 such scenarios across 10 leadership dimensions — teamwork, resilience, initiative, and more."

**Действие / Action:** Показать вопрос, провести по вариантам ответов. Не отвечать — просто показать интерфейс. Нажать «Далее» для показа второго вопроса.

> **RU:** «Также есть секция эссе — пять рефлексивных вопросов. ИИ анализирует критическое мышление, аргументацию и конкретность примеров. Но давайте перейдём к самому интересному — что видит комиссия.»

> **EN:** "There's also an essay section — five reflective questions. AI analyzes critical thinking, argumentation, and specificity. But let's move to the exciting part — what the committee sees."

**Действие / Action:** Выйти из аккаунта кандидата (кнопка выхода в верхнем правом углу).

---

## 1:30–3:00 — Дашборд комиссии / Committee Dashboard (wow-момент)

**[Показать: страница логина]**

> **RU:** «Теперь заходим как член комиссии.»

> **EN:** "Now let's log in as a committee member."

**Действие / Action:** Перейти на `http://localhost:3000/login`. Ввести:
- Email: `committee@invisionu.kz`
- Пароль: `committee123`
- Нажать «Войти»

**[Показать: дашборд со списком кандидатов]**

> **RU:** «Обратите внимание: комиссия не видит имён. Не видит школ. Не видит городов. Это слепая проверка — blind review. Единственное, что видно — баллы, рекомендация ИИ и поведенческие теги. Это сделано специально: студент из аула и студент из НИШ оцениваются по одним и тем же критериям, без предвзятости.»

> **EN:** "Notice: the committee can't see names. Can't see schools. Can't see cities. This is blind review. The only things visible are scores, AI recommendation, and behavioral tags. By design — a student from a rural village and a student from NIS are evaluated on the same criteria, without bias."

**Действие / Action:** Провести по списку кандидатов, показать что имена скрыты. Нажать на первого кандидата.

**[Показать: карточка кандидата]**

> **RU:** «Вот карточка кандидата. Сверху — рекомендация ИИ с текстовым обоснованием. Система пишет: "Кандидат демонстрирует сильное соответствие по Вклад в сообщество и Стойкость." Это не чёрный ящик — каждый балл объясним.»

> **EN:** "Here's the candidate card. At the top — AI recommendation with a narrative explanation. The system writes: 'Candidate demonstrates strong alignment in Community Impact and Resilience.' This is not a black box — every score is explainable."

**Действие / Action:** Прокрутить до радарной диаграммы.

> **RU:** «Радарная диаграмма — 10 измерений лидерства. Видно, где кандидат силён, а где есть зоны роста. Здесь показаны два значения: сырой балл и скорректированный. Разница — это Distance Traveled.»

> **EN:** "The radar chart — 10 leadership dimensions. You can see where the candidate is strong and where there's room for growth. Two values are shown: raw score and adjusted. The difference is Distance Traveled."

**Действие / Action:** Навести на точки радарной диаграммы, показать разницу raw/adjusted.

> **RU:** «Distance Traveled — это наша ключевая инновация. Студент из аула, у которого не было ни репетиторов, ни быстрого интернета, ни библиотеки — получает справедливую корректировку. Не подарок, а признание реальных барьеров. Максимум — 15 баллов, и формула полностью прозрачна.»

> **EN:** "Distance Traveled is our key innovation. A student from a rural village who had no tutors, no fast internet, no library — gets a fair adjustment. Not a gift, but recognition of real barriers. Maximum — 15 points, and the formula is fully transparent."

**Действие / Action:** Вернуться к списку. Нажать на другого кандидата для сравнения.

> **RU:** «Теперь посмотрим на другого кандидата — совершенно другой профиль. Комиссия может сравнить их бок о бок, опираясь на данные, а не на впечатления.»

> **EN:** "Now let's look at another candidate — completely different profile. The committee can compare them side by side, based on data, not impressions."

---

## 3:00–4:00 — Траектория роста и объяснимость / Growth Trajectory + Explainability

**[Показать: карточка кандидата с высоким Distance Traveled]**

> **RU:** «Вот что интересно. Этот кандидат — не лидер по сырым баллам. Но система находит скрытый талант. Смотрите: качество эссе значительно выше среднего SJT-балла. Это сигнал — человек обладает самосознанием и потенциалом роста, который не видно в тестовых ответах.»

> **EN:** "Here's what's interesting. This candidate isn't the leader in raw scores. But the system finds hidden talent. Look: essay quality is significantly above the average SJT score. That's a signal — this person has self-awareness and growth potential that isn't visible in test answers alone."

**Действие / Action:** Прокрутить к секции эссе.

> **RU:** «Обратная связь ИИ по эссе — четыре критерия: критическое мышление, аргументация, саморефлексия и конкретность. Для каждого — балл и текстовый комментарий с цитатами из ответа кандидата.»

> **EN:** "AI feedback on the essay — four criteria: critical thinking, argumentation, self-reflection, and specificity. For each — a score and text commentary with quotes from the candidate's response."

**Действие / Action:** Показать поведенческие теги.

> **RU:** «Поведенческие теги формируются на основе анализа паттернов по всем 100 ответам. "Ориентирован на действие", "Искатель консенсуса" — это не ярлыки, а характеристики стиля принятия решений. Помогают комиссии задать правильные вопросы на интервью.»

> **EN:** "Behavioral tags are formed by analyzing patterns across all 100 answers. 'Action-Oriented', 'Consensus-Seeker' — these aren't labels, they're decision-making style characteristics. They help the committee ask the right interview questions."

> **RU:** «Главное: это не чёрный ящик. SJT-оценка — чистая математика, ноль токенов ИИ. ИИ используется только для эссе и генерации вопросов. Каждый балл объясним, каждая рекомендация обоснована.»

> **EN:** "The key point: this is not a black box. SJT scoring is pure math, zero AI tokens. AI is only used for essays and question generation. Every score is explainable, every recommendation is justified."

---

## 4:00–4:30 — Эффект автоматизации / Automation Impact

**[Показать: админ-панель или слайд с цифрами]**

> **RU:** «Давайте вернёмся к цифрам. 667 часов ручной проверки превращаются в 2 минуты обработки ИИ. Комиссия больше не читает тысячу сырых заявок — она работает с отобранными кандидатами, у которых уже есть профиль, рекомендация и подготовленные вопросы для интервью.»

> **EN:** "Let's go back to the numbers. 667 hours of manual review become 2 minutes of AI processing. The committee no longer reads a thousand raw applications — they work with shortlisted candidates who already have a profile, recommendation, and prepared interview questions."

**Действие / Action:** Перейти на `http://localhost:3000/admin` и показать статистику. Если админ-панель недоступна — показать слайд презентации "Automation Impact".

> **RU:** «Система готова к интеграции. Webhook API для подключения к существующим CRM, экспорт в CSV, HTML-отчёты. Это не замена комиссии — это инструмент, который делает их работу в сотни раз эффективнее.»

> **EN:** "The system is ready for integration. Webhook API for connecting to existing CRMs, CSV export, HTML reports. This doesn't replace the committee — it's a tool that makes their work hundreds of times more efficient."

---

## 4:30–5:00 — Закрытие / Closing

**[Показать: слайд "Спасибо" или landing page]**

> **RU:** «Мы не просто фильтруем по баллам. Мы находим студентов, которые вырастут больше всех. Студент из аула, который преодолел всё — отсутствие интернета, репетиторов, библиотеки — и при этом показал 65 баллов, может оказаться ценнее для программы, чем студент из НИШ с 80 баллами. inVision U видит это и делает видимым для комиссии.»

> **EN:** "We don't just filter by scores. We find the students who will grow the most. A student from a rural village who overcame everything — no internet, no tutors, no library — and still scored 65, may be more valuable to the program than a NIS student with 80. inVision U sees this and makes it visible to the committee."

**Пауза 2 секунды.**

> **RU:** «Платформа работает. Код открыт для аудита. Готовы к вопросам.»

> **EN:** "The platform works. Code is open for audit. Ready for questions."

---

## Технические заметки для демонстратора

### Учётные записи / Credentials:
| Роль / Role | Email | Пароль / Password |
|-------------|-------|-------------------|
| Кандидат / Candidate | `aisha@example.com` | `Demo1234` |
| Комиссия / Committee | `committee@invisionu.kz` | `committee123` |

### URL маршруты / Routes:
| Страница / Page | URL |
|-----------------|-----|
| Landing | `http://localhost:3000` |
| Логин / Login | `http://localhost:3000/login` |
| Тест / Test (после логина) | `http://localhost:3000/test` |
| Дашборд комиссии / Committee Dashboard | `http://localhost:3000/dashboard` |
| Админ-панель / Admin | `http://localhost:3000/admin` |

### Перед демо / Pre-demo checklist:
1. Убедиться, что бэкенд запущен / Backend running: `go run ./api/main.go`
2. Убедиться, что фронтенд запущен / Frontend running: `cd web && npm run dev`
3. Загрузить демо-данные / Load demo data: команда `/demo` в Telegram-боте или seeder
4. Проверить, что все кандидаты обработаны / All candidates processed (status: "completed")
5. Открыть браузер в режиме инкогнито / Incognito browser for clean session
6. Язык интерфейса: русский / Interface language: Russian (переключатель в верхнем правом углу)

### Ответы на частые вопросы / Backup Q&A:

**«Почему 100 вопросов?» / "Why 100 questions?"**
> Исследования SJT показывают, что для надёжного измерения нужно ~10 вопросов на измерение. 10 измерений x 10 = 100. / SJT research shows ~10 questions per dimension for reliable measurement. 10 dimensions x 10 = 100.

**«Насколько точна оценка эссе ИИ?» / "How accurate is AI essay scoring?"**
> ИИ оценивает по 4 критериям: критическое мышление, аргументация, саморефлексия, конкретность. Цитирует конкретные фразы из эссе. 7 провайдеров ИИ с автоматическим переключением. / AI scores on 4 rubrics with direct quotes. 7 providers with automatic failover.

**«Что если кандидат пытается обмануть систему?» / "What if a candidate games the test?"**
> Оценка согласованности это выявляет — противоречивые ответы по одному измерению помечаются. Плюс секция эссе требует подлинной рефлексии. / Consistency scoring detects this — contradictory answers within a dimension get flagged. Plus essays require genuine reflection.

**«Почему не использовать просто ЕНТ?» / "Why not just use ENT?"**
> ЕНТ измеряет академические знания. Мы измеряем лидерский потенциал — как человек справляется с этическими дилеммами, конфликтами в команде, общественными вызовами. Это ортогональные навыки. / ENT measures academic knowledge. We measure leadership potential — ethical dilemmas, team conflicts, community challenges. These are orthogonal skills.
