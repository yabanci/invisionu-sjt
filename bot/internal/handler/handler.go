package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"invisionu-sjt/bot/internal/client"
	"invisionu-sjt/bot/internal/state"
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
				tgbotapi.NewInlineKeyboardButtonData("Kazakh only", "lang:kazakh_only"),
				tgbotapi.NewInlineKeyboardButtonData("Russian only", "lang:russian_only"),
			},
			{
				tgbotapi.NewInlineKeyboardButtonData("Bilingual", "lang:bilingual"),
				tgbotapi.NewInlineKeyboardButtonData("Trilingual", "lang:trilingual"),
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
		h.sendMessage(chatID, "Failed to load questions. Try /start.")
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
		h.sendMessage(chatID, "No active test to pause.")
		return
	}
	st.Status = state.StatusPaused
	_ = h.states.Save(ctx, st)
	h.sendMessage(chatID, "⏸ Test paused. Use /resume to continue.")
}

func (h *Handler) handleResume(ctx context.Context, chatID, telegramID int64) {
	st, _ := h.states.Get(ctx, telegramID)
	if st == nil {
		h.sendMessage(chatID, "No saved test. Use /start.")
		return
	}
	if st.Status != state.StatusPaused {
		h.sendMessage(chatID, "Test is not paused.")
		return
	}
	st.Status = state.StatusInProgress
	_ = h.states.Save(ctx, st)
	h.sendMessage(chatID, fmt.Sprintf("▶️ Resuming from question %d/%d", st.CurrentQ+1, st.TotalQ))
}

func (h *Handler) handleCancel(ctx context.Context, chatID, telegramID int64) {
	_ = h.states.Delete(ctx, telegramID)
	h.sendMessage(chatID, "Test cancelled. Your answers were saved. Start again with /start.")
}

func (h *Handler) handleText(ctx context.Context, chatID, telegramID int64, text string) {
	st, _ := h.states.Get(ctx, telegramID)
	if st == nil {
		h.sendMessage(chatID, "Use buttons to answer. Commands: /start /pause /resume /cancel")
		return
	}

	if st.Status == state.StatusProfiling {
		h.handleProfileText(ctx, chatID, text, st)
		return
	}

	if st.EssayPhase && st.Status == state.StatusInProgress {
		h.handleEssayText(ctx, chatID, text, st)
		return
	}

	h.sendMessage(chatID, "Use buttons to answer. Commands: /start /pause /resume /cancel")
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
		// All SJT questions answered — transition to essay phase
		h.sendMessage(chatID, "✅ All ranking questions done!")
		h.startEssayPhase(ctx, chatID, st)
		return
	}

	// Send next question
	questions, err := h.api.GetQuestions(st.Token)
	if err != nil || st.CurrentQ >= len(questions) {
		return
	}

	q := questions[st.CurrentQ]
	h.sendQuestion(ctx, chatID, q, st.CurrentQ+1, st.TotalQ)

	_ = completedQID
}

func (h *Handler) startEssayPhase(ctx context.Context, chatID int64, st *state.AttemptState) {
	essays, err := h.api.GetEssayQuestions(st.Token)
	if err != nil || len(essays) == 0 {
		// No essay questions — complete immediately
		h.completeAttempt(ctx, chatID, st)
		return
	}

	st.EssayPhase = true
	st.CurrentEssay = 0
	st.TotalEssays = len(essays)
	st.EssayAnswers = make(map[string]string)
	_ = h.states.Save(ctx, st)

	h.sendMessage(chatID, fmt.Sprintf("📝 Now, %d essay questions. Type your answer as a text message.", len(essays)))
	h.sendEssayQuestion(chatID, essays[0], 1, len(essays))
}

func (h *Handler) sendEssayQuestion(chatID int64, eq *client.EssayQuestion, current, total int) {
	text := fmt.Sprintf("📝 *Essay %d/%d*\n\n%s\n\n_Type your response below:_", current, total, eq.Body)
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "Markdown"
	h.bot.Send(msg) //nolint:errcheck
}

func (h *Handler) handleEssayText(ctx context.Context, chatID int64, text string, st *state.AttemptState) {
	essays, err := h.api.GetEssayQuestions(st.Token)
	if err != nil || st.CurrentEssay >= len(essays) {
		h.completeAttempt(ctx, chatID, st)
		return
	}

	currentEssay := essays[st.CurrentEssay]
	st.EssayAnswers[currentEssay.ID] = text
	st.CurrentEssay++
	_ = h.states.Save(ctx, st)

	if st.CurrentEssay >= st.TotalEssays {
		// Submit essays, then SJT answers, then complete
		if st.Token != "" && st.AttemptID != "" {
			// SJT answers first (accumulated in Redis state)
			if len(st.Answers) > 0 {
				sjtAnswers := make([]map[string]interface{}, 0, len(st.Answers))
				for qID, rankings := range st.Answers {
					sjtAnswers = append(sjtAnswers, map[string]interface{}{
						"question_id": qID,
						"rankings":    rankings,
					})
				}
				if err := h.api.SubmitAnswers(st.Token, st.AttemptID, sjtAnswers); err != nil {
					log.Printf("handleEssayText: submit SJT answers: %v", err)
				}
			}

			// Then essays
			essayAnswers := make([]map[string]string, 0, len(st.EssayAnswers))
			for qID, response := range st.EssayAnswers {
				essayAnswers = append(essayAnswers, map[string]string{
					"essay_question_id": qID,
					"response":          response,
				})
			}
			if len(essayAnswers) > 0 {
				if err := h.api.SubmitEssays(st.Token, st.AttemptID, essayAnswers); err != nil {
					log.Printf("handleEssayText: submit essays: %v", err)
				}
			}

			// Finally complete
			if err := h.api.CompleteAttempt(st.Token, st.AttemptID); err != nil {
				log.Printf("handleEssayText: complete attempt: %v", err)
			}
		}
		st.Status = state.StatusCompleted
		_ = h.states.Save(ctx, st)
		h.sendMessage(chatID, "🎉 Test complete! Your answers are being scored. Results will be available to the committee.")
		return
	}

	nextEssay := essays[st.CurrentEssay]
	h.sendEssayQuestion(chatID, nextEssay, st.CurrentEssay+1, st.TotalEssays)
}

func (h *Handler) completeAttempt(ctx context.Context, chatID int64, st *state.AttemptState) {
	if st.Token != "" && st.AttemptID != "" {
		// Submit SJT answers that were accumulated in Redis state
		if len(st.Answers) > 0 {
			answers := make([]map[string]interface{}, 0, len(st.Answers))
			for qID, rankings := range st.Answers {
				answers = append(answers, map[string]interface{}{
					"question_id": qID,
					"rankings":    rankings,
				})
			}
			if err := h.api.SubmitAnswers(st.Token, st.AttemptID, answers); err != nil {
				log.Printf("completeAttempt: submit answers: %v", err)
			}
		}

		if err := h.api.CompleteAttempt(st.Token, st.AttemptID); err != nil {
			log.Printf("completeAttempt: %v", err)
		}
	}
	st.Status = state.StatusCompleted
	_ = h.states.Save(ctx, st)
	h.sendMessage(chatID, "🎉 Test complete! Your answers are being scored. Results will be available to the committee.")
}

func (h *Handler) sendQuestion(_ context.Context, chatID int64, q *client.Question, current, total int) {
	var opts []client.Option
	_ = json.Unmarshal(q.Options, &opts)

	text := fmt.Sprintf("❓ *Question %d/%d* · Dimension %d [%s]\n\n%s",
		current, total, q.Dimension, q.Technique, q.Body)

	if q.Context != nil {
		text += "\n\n_" + *q.Context + "_"
	}

	text += "\n\nRate each option (1=Most Me, 4=Least Me):"

	// Build inline keyboard: one row per option, 4 rank buttons
	keyboard := make([][]tgbotapi.InlineKeyboardButton, 0, len(opts)*2)

	rankEmojis := []string{"①", "②", "③", "④"}
	for _, opt := range opts {
		// Option label row
		keyboard = append(keyboard, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				fmt.Sprintf("%s. %s", opt.Label, opt.Text), "noop",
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
	switch strings.ToLower(langCode) {
	case "kk", "kz":
		return "kk"
	case "ru":
		return "ru"
	default:
		return "en"
	}
}

func welcomeText(_ string) string {
	return "👋 Welcome to inVision U SJT!\n\nBefore the test, we'll ask a few background questions."
}

func profileSchoolText(_ string) string {
	return "What is the name of your school?"
}

func profileCityText(_ string) string {
	return "What city or town do you live in?"
}

func profileLanguageText(_ string) string {
	return "What language do you speak at home?"
}

func startTestText(_ string) string {
	return "Great! Let's start the test.\n\nRate each option from 1 (Most Me) to 4 (Least Me)."
}
