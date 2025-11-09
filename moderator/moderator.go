package moderator

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	tgbot "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"go.uber.org/zap"
)

type approveHandler func(text string, imageURL string)

type Moderator struct {
	botToken   string
	adminIDs   []int64
	allowedIDs []int64
	logger     *zap.Logger
	bot        *tgbot.BotAPI
	onApprove  approveHandler
	queueMu    sync.Mutex
	pending    []queuedItem
	miniappURL string
}

type queuedItem struct {
	ID        int       `json:"id"`
	Text      string    `json:"text"`
	Image     string    `json:"image"`
	CreatedAt time.Time `json:"created_at"`
	Source    string    `json:"source,omitempty"`
	Status    string    `json:"status"` // pending, approved, rejected
}

type NewsItem struct {
	ID        int       `json:"id"`
	Text      string    `json:"text"`
	Image     string    `json:"image"`
	CreatedAt time.Time `json:"created_at"`
	Source    string    `json:"source,omitempty"`
	Status    string    `json:"status"`
}

func NewModerator(botToken string, adminIDs []int64, allowedIDs []int64, logger *zap.Logger) *Moderator {
	return &Moderator{
		botToken:   botToken,
		adminIDs:   adminIDs,
		allowedIDs: allowedIDs,
		logger:     logger,
	}
}

func (m *Moderator) Start(ctx context.Context) error {
	if m.botToken == "" {
		return fmt.Errorf("telegram token is not set")
	}

	bot, err := tgbot.NewBotAPI(m.botToken)
	if err != nil {
		return fmt.Errorf("failed to create bot API: %w", err)
	}
	m.bot = bot

	u := tgbot.NewUpdate(0)
	u.Timeout = 30
	updates := bot.GetUpdatesChan(u)

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case upd := <-updates:
				m.handleUpdate(upd)
			}
		}
	}()
	return nil
}

func (m *Moderator) OnApprove(h approveHandler) { m.onApprove = h }

func (m *Moderator) SetMiniAppURL(url string) { m.miniappURL = url }

func (m *Moderator) isAdmin(userID int64) bool {
	for _, id := range m.adminIDs {
		if id == userID {
			return true
		}
	}
	return false
}

func (m *Moderator) isAllowed(userID int64) bool {
	for _, id := range m.allowedIDs {
		if id == userID {
			return true
		}
	}
	return false
}

func (m *Moderator) Submit(text string, imageURL string) {
	m.queueMu.Lock()
	idx := len(m.pending)
	item := queuedItem{
		ID:        idx,
		Text:      text,
		Image:     imageURL,
		CreatedAt: time.Now(),
		Status:    "pending",
	}
	m.pending = append(m.pending, item)
	m.queueMu.Unlock()

	// Notify only admins in their private chats
	for _, admin := range m.adminIDs {
		// Дополнительная проверка: убеждаемся, что админ все еще в списке разрешенных
		if !m.isAllowed(admin) {
			m.logger.Warn("Admin user is not in allowed list",
				zap.Int64("admin_id", admin),
			)
			continue
		}

		kb := tgbot.NewInlineKeyboardMarkup(
			tgbot.NewInlineKeyboardRow(
				tgbot.NewInlineKeyboardButtonData("✅ Одобрить", m.cbData("approve", idx)),
				tgbot.NewInlineKeyboardButtonData("✏️ Редактировать", m.cbData("edit", idx)),
				tgbot.NewInlineKeyboardButtonData("🗑️ Отклонить", m.cbData("reject", idx)),
			),
		)
		msg := tgbot.NewMessage(admin, "🔍 Новая новость для модерации:\n\n"+text)
		msg.ReplyMarkup = kb
		_, _ = m.bot.Send(msg)
	}
}

func (m *Moderator) cbData(action string, idx int) string {
	return action + ":" + fmtInt(idx)
}

func fmtInt(n int) string {
	// minimal alloc
	return strconv.Itoa(n)
}

func (m *Moderator) handleUpdate(upd tgbot.Update) {
	// Проверяем все входящие сообщения на авторизацию
	var userID int64
	var username string

	if upd.CallbackQuery != nil {
		userID = upd.CallbackQuery.From.ID
		username = upd.CallbackQuery.From.UserName
	} else if upd.Message != nil {
		userID = upd.Message.From.ID
		username = upd.Message.From.UserName
	} else {
		// Игнорируем неизвестные типы обновлений
		return
	}

	// Проверяем, есть ли у пользователя доступ
	if !m.isAllowed(userID) {
		m.logger.Warn("Unauthorized access attempt",
			zap.Int64("user_id", userID),
			zap.String("username", username),
			zap.String("update_type", m.getUpdateType(upd)),
		)

		// Отправляем сообщение об отказе в доступе
		if upd.Message != nil {
			msg := tgbot.NewMessage(userID, "❌ У вас нет доступа к этому боту.")
			_, _ = m.bot.Send(msg)
		} else if upd.CallbackQuery != nil {
			m.answer(upd.CallbackQuery, "❌ У вас нет доступа к этому боту.")
		}
		return
	}

	if upd.CallbackQuery != nil {
		cq := upd.CallbackQuery
		// Дополнительная проверка: только админы могут модерировать
		if !m.isAdmin(cq.From.ID) {
			m.logger.Warn("Unauthorized moderation attempt",
				zap.Int64("user_id", cq.From.ID),
				zap.String("username", cq.From.UserName),
			)
			m.answer(cq, "❌ У вас нет прав для модерации")
			return
		}
		parts := strings.Split(cq.Data, ":")
		if len(parts) != 2 {
			return
		}
		idx, err := strconv.Atoi(parts[1])
		if err != nil {
			return
		}
		switch parts[0] {
		case "approve":
			item := m.getItem(idx)
			if item == nil {
				return
			}
			if m.onApprove != nil {
				m.onApprove(item.Text, item.Image)
			}
			m.deleteItem(idx)
			m.answer(cq, "Опубликовано")
		case "reject":
			m.deleteItem(idx)
			m.answer(cq, "Отклонено")
		case "edit":
			// Ask for new text via ForceReply
			msg := tgbot.NewMessage(cq.From.ID, "Отправьте новый текст для новости")
			msg.ReplyMarkup = tgbot.ForceReply{ForceReply: true, Selective: true}
			_, _ = m.bot.Send(msg)
			// Mark editing index in chat state
			m.setEditing(cq.From.ID, idx)
			m.answer(cq, "Жду новый текст…")
		}
	} else if upd.Message != nil {
		// Обработка обычных сообщений
		if upd.Message.IsCommand() {
			// Обработка команд
			switch upd.Message.Command() {
			case "start":
				text := "✅ Добро пожаловать! У вас есть доступ к боту."
				msg := tgbot.NewMessage(userID, text)

				// Добавляем кнопку Mini App если URL настроен и пользователь админ
				// Примечание: go-telegram-bot-api/v5 может не поддерживать WebApp кнопки напрямую
				// Используем URL как временное решение - пользователь может открыть Mini App через ссылку
				// Для полноценной поддержки WebApp может потребоваться обновление библиотеки
				if m.miniappURL != "" && m.isAdmin(userID) {
					webAppBtn := tgbot.NewInlineKeyboardButtonURL("🚀 Управление новостями", m.miniappURL)
					kb := tgbot.NewInlineKeyboardMarkup(
						tgbot.NewInlineKeyboardRow(webAppBtn),
					)
					msg.ReplyMarkup = kb
				}

				_, _ = m.bot.Send(msg)
			case "help":
				helpText := "🤖 Доступные команды:\n\n"
				if m.isAdmin(userID) {
					helpText += "👑 Админские функции:\n"
					helpText += "• Модерация новостей через кнопки\n"
					helpText += "• Редактирование новостей\n"
					helpText += "• Одобрение/отклонение контента\n\n"
				}
				helpText += "ℹ️ Общие команды:\n"
				helpText += "• /start - приветствие\n"
				helpText += "• /help - эта справка"

				msg := tgbot.NewMessage(userID, helpText)
				_, _ = m.bot.Send(msg)
			default:
				msg := tgbot.NewMessage(userID, "❓ Неизвестная команда. Используйте /help для справки.")
				_, _ = m.bot.Send(msg)
			}
		} else if upd.Message.ReplyToMessage != nil {
			// Handle edit reply - только админы могут редактировать
			if !m.isAdmin(userID) {
				m.logger.Warn("Unauthorized edit attempt",
					zap.Int64("user_id", userID),
					zap.String("username", upd.Message.From.UserName),
				)
				msg := tgbot.NewMessage(userID, "❌ У вас нет прав для редактирования новостей.")
				_, _ = m.bot.Send(msg)
				return
			}
			idx, ok := m.getEditing(userID)
			if !ok {
				return
			}
			m.clearEditing(userID)
			newText := upd.Message.Text
			m.updateItem(idx, func(it *queuedItem) { it.Text = newText })
			// Resend preview with buttons
			item := m.getItem(idx)
			if item == nil {
				return
			}
			kb := tgbot.NewInlineKeyboardMarkup(
				tgbot.NewInlineKeyboardRow(
					tgbot.NewInlineKeyboardButtonData("✅ Одобрить", m.cbData("approve", idx)),
					tgbot.NewInlineKeyboardButtonData("✏️ Редактировать", m.cbData("edit", idx)),
					tgbot.NewInlineKeyboardButtonData("🗑️ Отклонить", m.cbData("reject", idx)),
				),
			)
			msg := tgbot.NewMessage(userID, item.Text)
			msg.ReplyMarkup = kb
			_, _ = m.bot.Send(msg)
		} else if upd.Message != nil {
			// Проверяем наличие WebApp данных через доступ к полю напрямую
			// WebAppData может быть отправлено через tg.sendData() в Mini App
			// В этом случае данные приходят как обычное сообщение с текстом
			// Для обработки данных от Mini App используйте API напрямую
		} else {
			// Обычные сообщения от авторизованных пользователей
			msg := tgbot.NewMessage(userID, "ℹ️ Используйте /help для справки по командам.")
			_, _ = m.bot.Send(msg)
		}
	}
}

// getUpdateType возвращает тип обновления для логирования
func (m *Moderator) getUpdateType(upd tgbot.Update) string {
	if upd.CallbackQuery != nil {
		return "callback_query"
	} else if upd.Message != nil {
		if upd.Message.IsCommand() {
			return "command"
		} else if upd.Message.ReplyToMessage != nil {
			return "reply"
		}
		return "message"
	}
	return "unknown"
}

// simple in-memory editing state
var editMu sync.Mutex
var editingByUser = map[int64]int{}

func (m *Moderator) setEditing(userID int64, idx int) {
	editMu.Lock()
	defer editMu.Unlock()
	editingByUser[userID] = idx
}
func (m *Moderator) getEditing(userID int64) (int, bool) {
	editMu.Lock()
	defer editMu.Unlock()
	idx, ok := editingByUser[userID]
	return idx, ok
}
func (m *Moderator) clearEditing(userID int64) {
	editMu.Lock()
	defer editMu.Unlock()
	delete(editingByUser, userID)
}

func (m *Moderator) getItem(idx int) *queuedItem {
	m.queueMu.Lock()
	defer m.queueMu.Unlock()
	if idx < 0 || idx >= len(m.pending) {
		return nil
	}
	it := m.pending[idx]
	return &it
}

func (m *Moderator) deleteItem(idx int) {
	m.queueMu.Lock()
	defer m.queueMu.Unlock()
	if idx < 0 || idx >= len(m.pending) {
		return
	}
	m.pending = append(m.pending[:idx], m.pending[idx+1:]...)
}

func (m *Moderator) updateItem(idx int, f func(*queuedItem)) {
	m.queueMu.Lock()
	defer m.queueMu.Unlock()
	if idx < 0 || idx >= len(m.pending) {
		return
	}
	f(&m.pending[idx])
}

func (m *Moderator) answer(cq *tgbot.CallbackQuery, text string) {
	_, _ = m.bot.Request(tgbot.NewCallback(cq.ID, text))
}

// Публичные методы для тестирования
func (m *Moderator) IsAdmin(userID int64) bool {
	return m.isAdmin(userID)
}

func (m *Moderator) IsAllowed(userID int64) bool {
	return m.isAllowed(userID)
}

// UpdateUserLists обновляет списки пользователей (для динамического управления доступом)
func (m *Moderator) UpdateUserLists(adminIDs []int64, allowedIDs []int64) {
	m.queueMu.Lock()
	defer m.queueMu.Unlock()

	m.adminIDs = adminIDs
	m.allowedIDs = allowedIDs

	m.logger.Info("User lists updated",
		zap.Int("admin_count", len(adminIDs)),
		zap.Int("allowed_count", len(allowedIDs)),
	)
}

// GetUserStats возвращает статистику пользователей
func (m *Moderator) GetUserStats() (int, int) {
	m.queueMu.Lock()
	defer m.queueMu.Unlock()

	return len(m.adminIDs), len(m.allowedIDs)
}

// GetAllNews возвращает все новости для API
func (m *Moderator) GetAllNews() []NewsItem {
	m.queueMu.Lock()
	defer m.queueMu.Unlock()

	news := make([]NewsItem, len(m.pending))
	for i, item := range m.pending {
		news[i] = NewsItem{
			ID:        item.ID,
			Text:      item.Text,
			Image:     item.Image,
			CreatedAt: item.CreatedAt,
			Source:    item.Source,
			Status:    item.Status,
		}
	}
	return news
}

// GetNewsByID возвращает новость по ID
func (m *Moderator) GetNewsByID(id int) *NewsItem {
	m.queueMu.Lock()
	defer m.queueMu.Unlock()

	for _, item := range m.pending {
		if item.ID == id {
			return &NewsItem{
				ID:        item.ID,
				Text:      item.Text,
				Image:     item.Image,
				CreatedAt: item.CreatedAt,
				Source:    item.Source,
				Status:    item.Status,
			}
		}
	}
	return nil
}

// UpdateNews обновляет новость
func (m *Moderator) UpdateNews(id int, text string, imageURL string) bool {
	m.queueMu.Lock()
	defer m.queueMu.Unlock()

	for i := range m.pending {
		if m.pending[i].ID == id {
			m.pending[i].Text = text
			if imageURL != "" {
				m.pending[i].Image = imageURL
			}
			return true
		}
	}
	return false
}

// ApproveNews одобряет новость
func (m *Moderator) ApproveNews(id int) bool {
	m.queueMu.Lock()
	defer m.queueMu.Unlock()

	for i := range m.pending {
		if m.pending[i].ID == id {
			item := m.pending[i]
			if m.onApprove != nil {
				m.onApprove(item.Text, item.Image)
			}
			m.pending[i].Status = "approved"
			// Удаляем из очереди после одобрения
			m.pending = append(m.pending[:i], m.pending[i+1:]...)
			return true
		}
	}
	return false
}

// RejectNews отклоняет новость
func (m *Moderator) RejectNews(id int) bool {
	m.queueMu.Lock()
	defer m.queueMu.Unlock()

	for i := range m.pending {
		if m.pending[i].ID == id {
			m.pending[i].Status = "rejected"
			// Удаляем из очереди после отклонения
			m.pending = append(m.pending[:i], m.pending[i+1:]...)
			return true
		}
	}
	return false
}

// DeleteNews удаляет новость
func (m *Moderator) DeleteNews(id int) bool {
	m.queueMu.Lock()
	defer m.queueMu.Unlock()

	for i := range m.pending {
		if m.pending[i].ID == id {
			m.pending = append(m.pending[:i], m.pending[i+1:]...)
			return true
		}
	}
	return false
}
