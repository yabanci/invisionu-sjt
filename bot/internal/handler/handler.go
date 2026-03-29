package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/invisionu/sjt-bot/internal/client"
	"github.com/invisionu/sjt-bot/internal/state"
)

type Handler struct {
	bot     *tgbotapi.BotAPI
	api     *client.APIClient
	states  *state.Store
}

func New(bot *tgbotapi.BotAPI, api *client.APIClient, states *state.Store) *Handler {
	return &Handler{bot: bot, api: api, states: states}
}

func (h *Handler) HandleUpdate(ctx context.Context, update tgbotapi.Update) {
	if update.Message != nil {
		h.handleMessage(ctx, update.Message)
		return
	}
	if update.CallbackQuery != nil {
		h.handleCallback(ctx, update.CallbackQuery)
		return
	}
}

func (h *Handler) handleMessage(ctx context.Context, msg *tgbotapi.Message) {
	chatID := msg.Chat.ID
	telegramID := msg.From.ID

	switch msg.Command() {
	case "start":
		h.handleStart(ctx, chatID, telegramID, msg.From)
	case "pause":
		h.handlePause(ctx, chatID, telegramID)
	case "resume":
		h.handleResume(ctx, chatID, telegramID)
	case "cancel":
		h.handleCancel(ctx, chatID, telegramID)
	default:
		if msg.Text != "" && !strings.HasPrefix(msg.Text, "/") {
			h.handleText(ctx, chatID, telegramID, msg.Text)
		}
	}
}

func (h *Handler) handleStart(ctx context.Context, chatID, telegramID int64, from *tgbotapi.User) {
	locale := detectLocale(from.LanguageCode)
	name := strings.TrimSpace(from.FirstName + " " + from.LastName)

	// Try to get or create user token
	token, err := h.api.RegisterTelegramUser(telegramID, name, locale)
	if err != nil {
		log.Printf("handleStart: register user %d: %v", telegramID, err)
		token = ""
	}

	st := &state.AttemptState{
		TelegramID: telegramID,
		Status:     state.StatusProfiling,
		Locale:     locale,
		Answers:    make(map[string]map[string]int),
		Token:      token,
		ProfileStep: state.ProfileStepSchool,
	}

	if err := h.states.Save(ctx, st); err != nil {
		log.Printf("handleStart: save state: %v", err)
	}

	h.sendMessage(chatID, welcomeText(locale))
	h.sendProfileQuestion(chatID, state.ProfileStepSchool, locale)
}

func (h *Handler) sendProfileQuestion(chatID int64, step state.ProfileStep, locale string) {
	switch step {
	case state.ProfileStepSchool:
		h.sendMessage(chatID, profileSchoolText(locale))
	case state.ProfileStepCity:
		h.sendMessage(chatID, profileCityText(locale))
	case state.ProfileStepLanguage:
		h.sendLanguageKeyboard(chatID, locale)
	}
}

func (h *Handler) sendLanguageKeyboard(chatID int64, locale string) {
	msg := tgbotapi.NewMessage(chatID, profileLanguageText(locale))
	msg.ReplyMarkup = tgbotapi.InlineKeyboardMarkup{
		InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{
			{
				tgbotapi.NewInlineKeyboardButtonData("Казахский", "lang:kazakh_only"),
				tgbotapi.NewInlineKeyboardButtonData("Русский", "lang:russian_only"),
			},
			{
				tgbotapi.NewInlineKeyboardButtonData("Каз + Рус", "lang:bilingual"),
				tgbotapi.NewInlineKeyboardButtonData("Каз + Рус + Англ", "lang:trilingual"),
			},
		},
	}
	h.bot.Send(msg) //nolint:errcheck
}

func (h *Handler) finishProfileAndStartTest(ctx context.Context, chatID int64, st *state.AttemptState) {
	// Submit profile to API
	if st.Token != "" {
		if err := h.api.SubmitProfile(st.Token, st.ProfileSchool, st.ProfileCity, st.ProfileLanguage); err != nil {
			log.Printf("finishProfileAndStartTest: submit profile: %v", err)
		}
	}

	// Create attempt + load questions
	if st.Token != "" {
		attempt, err := h.api.CreateAttempt(st.Token, st.Locale)
		if err != nil {
			log.Printf("finishProfileAndStartTest: create attempt: %v", err)
		} else {
			st.AttemptID = attempt.ID
		}
	}

	questions, err := h.api.GetQuestions(st.Token)
	if err != nil || len(questions) == 0 {
		h.sendMessage(chatID, "Не удалось загрузить вопросы. Попробуй /start.")
		return
	}

	st.TotalQ = len(questions)
	st.Status = state.StatusInProgress
	st.CurrentQ = 0

	if err := h.states.Save(ctx, st); err != nil {
		log.Printf("finishProfileAndStartTest: save state: %v", err)
	}

	h.sendMessage(chatID, startTestText(st.Locale))
	h.sendQuestion(ctx, chatID, questions[0], 1, st.TotalQ)
}

func (h *Handler) handlePause(ctx context.Context, chatID, telegramID int64) {
	st, _ := h.states.Get(ctx, telegramID)
	if st == nil || st.Status != state.StatusInProgress {
		h.sendMessage(chatID, "Нет активного теста для паузы.")
		return
	}
	st.Status = state.StatusPaused
	_ = h.states.Save(ctx, st)
	h.sendMessage(chatID, "⏸ Тест поставлен на паузу. Используй /resume для продолжения.")
}

func (h *Handler) handleResume(ctx context.Context, chatID, telegramID int64) {
	st, _ := h.states.Get(ctx, telegramID)
	if st == nil {
		h.sendMessage(chatID, "Нет сохранённого теста. Используй /start.")
		return
	}
	if st.Status != state.StatusPaused {
		h.sendMessage(chatID, "Тест не на паузе.")
		return
	}
	st.Status = state.StatusInProgress
	_ = h.states.Save(ctx, st)
	h.sendMessage(chatID, fmt.Sprintf("▶️ Продолжаем с вопроса %d/%d", st.CurrentQ+1, st.TotalQ))
}

func (h *Handler) handleCancel(ctx context.Context, chatID, telegramID int64) {
	_ = h.states.Delete(ctx, telegramID)
	h.sendMessage(chatID, "Тест отменён. Твои ответы сохранены. Начни заново с /start.")
}

func (h *Handler) handleText(ctx context.Context, chatID, telegramID int64, text string) {
	st, _ := h.states.Get(ctx, telegramID)
	if st == nil {
		h.sendMessage(chatID, "Используй кнопки для ответов. Команды: /start /pause /resume /cancel")
		return
	}

	if st.Status == state.StatusProfiling {
		h.handleProfileText(ctx, chatID, text, st)
		return
	}

	h.sendMessage(chatID, "Используй кнопки для ответов. Команды: /start /pause /resume /cancel")
}

func (h *Handler) handleProfileText(ctx context.Context, chatID int64, text string, st *state.AttemptState) {
	switch st.ProfileStep {
	case state.ProfileStepSchool:
		st.ProfileSchool = strings.TrimSpace(text)
		st.ProfileStep = state.ProfileStepCity
		_ = h.states.Save(ctx, st)
		h.sendProfileQuestion(chatID, state.ProfileStepCity, st.Locale)

	case state.ProfileStepCity:
		st.ProfileCity = strings.TrimSpace(text)
		st.ProfileStep = state.ProfileStepLanguage
		_ = h.states.Save(ctx, st)
		h.sendProfileQuestion(chatID, state.ProfileStepLanguage, st.Locale)

	default:
		// Language step expects a callback, not text
		h.sendProfileQuestion(chatID, st.ProfileStep, st.Locale)
	}
}

func (h *Handler) handleCallback(ctx context.Context, cb *tgbotapi.CallbackQuery) {
	chatID := cb.Message.Chat.ID
	telegramID := cb.From.ID

	// Acknowledge callback
	h.bot.Send(tgbotapi.NewCallback(cb.ID, "")) //nolint:errcheck

	st, err := h.states.Get(ctx, telegramID)
	if err != nil || st == nil {
		return
	}

	// Language selection callback during profile step
	if st.Status == state.StatusProfiling {
		parts := strings.Split(cb.Data, ":")
		if len(parts) == 2 && parts[0] == "lang" {
			st.ProfileLanguage = parts[1]
			h.finishProfileAndStartTest(ctx, chatID, st)
		}
		return
	}

	if st.Status != state.StatusInProgress {
		return
	}

	// Callback data format: "rank:{question_id}:{option}:{rank}"
	parts := strings.Split(cb.Data, ":")
	if len(parts) != 4 || parts[0] != "rank" {
		return
	}
	qID, optionLabel, rankStr := parts[1], parts[2], parts[3]

	var rank int
	fmt.Sscanf(rankStr, "%d", &rank)

	if st.Answers[qID] == nil {
		st.Answers[qID] = make(map[string]int)
	}

	// Remove any existing rank for this value (maintain uniqueness)
	for opt, r := range st.Answers[qID] {
		if r == rank && opt != optionLabel {
			delete(st.Answers[qID], opt)
		}
	}
	st.Answers[qID][optionLabel] = rank

	if err := h.states.Save(ctx, st); err != nil {
		log.Printf("handleCallback: save state: %v", err)
	}

	// Check if all 4 options ranked for this question
	if len(st.Answers[qID]) == 4 {
		// Auto-advance to next question
		h.advanceQuestion(ctx, chatID, telegramID, st, qID)
	} else {
		// Update message to show current rankings
		h.editQuestionMessage(ctx, cb.Message, st, qID)
	}
}

func (h *Handler) advanceQuestion(ctx context.Context, chatID, telegramID int64, st *state.AttemptState, completedQID string) {
	st.CurrentQ++
	_ = h.states.Save(ctx, st)

	if st.CurrentQ >= st.TotalQ {
		// All questions answered — complete
		h.sendMessage(chatID, "✅ Все ответы получены! Анализируем результаты...")
		return
	}

	// Send next question
	questions, err := h.api.GetQuestions("")
	if err != nil || st.CurrentQ >= len(questions) {
		return
	}

	q := questions[st.CurrentQ]
	h.sendQuestion(ctx, chatID, q, st.CurrentQ+1, st.TotalQ)

	_ = completedQID
}

func (h *Handler) sendQuestion(_ context.Context, chatID int64, q *client.Question, current, total int) {
	var opts []client.Option
	_ = json.Unmarshal(q.Options, &opts)

	text := fmt.Sprintf("❓ *Вопрос %d/%d* · Измерение %d [%s]\n\n%s",
		current, total, q.Dimension, q.Technique, q.BodyRu)

	if q.ContextRu != nil {
		text += "\n\n_" + *q.ContextRu + "_"
	}

	text += "\n\nОцени каждый вариант (1=Most Me, 4=Least Me):"

	// Build inline keyboard: one row per option, 4 rank buttons
	keyboard := make([][]tgbotapi.InlineKeyboardButton, 0, len(opts)*2)

	rankEmojis := []string{"①", "②", "③", "④"}
	for _, opt := range opts {
		// Option label row
		keyboard = append(keyboard, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				fmt.Sprintf("%s. %s", opt.Label, opt.TextRu), "noop",
			),
		))
		// Rank buttons row
		rankRow := make([]tgbotapi.InlineKeyboardButton, 4)
		for i, emoji := range rankEmojis {
			rankRow[i] = tgbotapi.NewInlineKeyboardButtonData(
				emoji,
				fmt.Sprintf("rank:%s:%s:%d", q.ID, opt.Label, i+1),
			)
		}
		keyboard = append(keyboard, rankRow)
	}

	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "Markdown"
	msg.ReplyMarkup = tgbotapi.InlineKeyboardMarkup{InlineKeyboard: keyboard}
	h.bot.Send(msg) //nolint:errcheck
}

func (h *Handler) editQuestionMessage(_ context.Context, original *tgbotapi.Message, st *state.AttemptState, qID string) {
	// Show updated selection state (simplified — just acknowledge)
	_ = original
	_ = st
	_ = qID
}

func (h *Handler) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	h.bot.Send(msg) //nolint:errcheck
}

func detectLocale(langCode string) string {
	switch {
	case strings.HasPrefix(langCode, "ru"):
		return "ru"
	case strings.HasPrefix(langCode, "kk"):
		return "kk"
	default:
		return "ru"
	}
}

func welcomeText(locale string) string {
	switch locale {
	case "en":
		return "👋 Welcome to inVision U SJT!\n\nBefore the test, we'll ask a few background questions."
	case "kk":
		return "👋 inVision U SJT-ке қош келдіңіз!\n\nТесттен бұрын бірнеше сұрақ қоямыз."
	default:
		return "👋 Добро пожаловать в inVision U SJT!\n\nПрежде чем начать тест, расскажи немного о себе."
	}
}

func profileSchoolText(locale string) string {
	switch locale {
	case "kk":
		return "Мектебіңнің атауы қандай?"
	default:
		return "Как называется твоя школа?"
	}
}

func profileCityText(locale string) string {
	switch locale {
	case "kk":
		return "Қай қалада немесе ауылда тұрасың?"
	default:
		return "В каком городе или посёлке ты живёшь?"
	}
}

func profileLanguageText(locale string) string {
	switch locale {
	case "kk":
		return "Үйде қандай тілде сөйлейсіңдер?"
	default:
		return "На каком языке вы разговариваете дома?"
	}
}

func startTestText(locale string) string {
	switch locale {
	case "kk":
		return "Отлично! Тестті бастаймыз. Әр нұсқаны 1-4 бойынша бағалаңыз."
	default:
		return "Отлично! Теперь начнём тест.\n\nОцени каждый вариант от 1 (Это я) до 4 (Это не я)."
	}
}
