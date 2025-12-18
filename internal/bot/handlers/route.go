package handlers

import (
	"fmt"
	"route-bot/internal/api/mapbox"
	"route-bot/internal/geo"
	"route-bot/pkg/logger"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type RouteHandler struct {
	mapboxClient *mapbox.Client
	logger       *logger.Logger
	userSessions map[int64]*Session
}

type Session struct {
	From         string
	FromLocation *geo.Location
	To           string
	ToLocation   *geo.Location
	Step         string
	Features     []mapbox.Feature
}

func NewRouteHandler(mapboxToken string, logger *logger.Logger) *RouteHandler {
	return &RouteHandler{
		mapboxClient: mapbox.NewClient(mapboxToken),
		logger:       logger,
		userSessions: make(map[int64]*Session),
	}
}

func (h *RouteHandler) Handle(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	if message.IsCommand() {
		switch message.Command() {
		case "start":
			h.handleStart(bot, message)
		case "route":
			h.handleRoute(bot, message)
		case "help":
			h.handleHelp(bot, message)
		default:
			msg := tgbotapi.NewMessage(message.Chat.ID, "Невідома команда. Використовуйте /help для допомоги.")
			bot.Send(msg)
		}
	} else {
		msg := tgbotapi.NewMessage(message.Chat.ID, "Використовуйте команду /route <від> -> <до> для побудови маршруту.")
		bot.Send(msg)
	}
}

func (h *RouteHandler) handleStart(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	text := "Вітаю! 👋\n\n" +
		"Я бот для побудови маршрутів. Можу розрахувати відстань і час подорожі між двома точками.\n\n" +
		"Використовуйте команду:\n" +
		"/route <від> -> <до>\n\n" +
		"Приклади:\n" +
		"• /route Київ -> Львів\n" +
		"• /route 50.4501,30.5234 -> 49.8397,24.0297\n" +
		"• /route Хрещатик, Київ -> Площа Ринок, Львів\n\n" +
		"Для допомоги: /help"

	msg := tgbotapi.NewMessage(message.Chat.ID, text)
	bot.Send(msg)
}

func (h *RouteHandler) handleHelp(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	text := "📍 Як користуватися ботом:\n\n" +
		"1️⃣ Введіть команду /route з двома адресами або координатами:\n" +
		"   /route <від> -> <до>\n\n" +
		"2️⃣ Формати введення:\n" +
		"   • Адреси: Київ, Хрещатик 1\n" +
		"   • Координати: 50.4501,30.5234\n\n" +
		"3️⃣ Якщо адреса неоднозначна, виберіть потрібний варіант з кнопок\n\n" +
		"4️⃣ Отримайте:\n" +
		"   • Відстань (км)\n" +
		"   • Час подорожі (хв)\n" +
		"   • Карту маршруту\n\n" +
		"Приклади:\n" +
		"• /route Київ -> Львів\n" +
		"• /route 50.4501,30.5234 -> Львів\n" +
		"• /route Майдан Незалежності, Київ -> Оперний театр, Львів"

	msg := tgbotapi.NewMessage(message.Chat.ID, text)
	bot.Send(msg)
}

func (h *RouteHandler) handleRoute(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	args := message.CommandArguments()
	if args == "" {
		msg := tgbotapi.NewMessage(message.Chat.ID, "Використання: /route <від> -> <до>\n\nПриклад:\n/route Київ -> Львів")
		bot.Send(msg)
		return
	}

	parts := strings.Split(args, "->")
	if len(parts) != 2 {
		msg := tgbotapi.NewMessage(message.Chat.ID, "Неправильний формат. Використовуйте: /route <від> -> <до>")
		bot.Send(msg)
		return
	}

	from := strings.TrimSpace(parts[0])
	to := strings.TrimSpace(parts[1])

	if from == "" || to == "" {
		msg := tgbotapi.NewMessage(message.Chat.ID, "Обидві адреси мають бути заповнені!")
		bot.Send(msg)
		return
	}

	h.processRoute(bot, message.Chat.ID, from, to)
}

func (h *RouteHandler) processRoute(bot *tgbotapi.BotAPI, chatID int64, from, to string) {
	statusMsg := tgbotapi.NewMessage(chatID, "Обробка запиту... 🔄")
	bot.Send(statusMsg)

	var fromLoc, toLoc *geo.Location
	var err error

	if geo.IsCoordinates(from) {
		fromLoc, err = geo.ParseCoordinates(from)
		if err != nil {
			msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Помилка координат початку: %v", err))
			bot.Send(msg)
			return
		}
	} else {
		geocodeResp, err := h.mapboxClient.Geocode(from)
		if err != nil {
			msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Помилка пошуку адреси початку: %v", err))
			bot.Send(msg)
			return
		}

		if len(geocodeResp.Features) > 1 {
			session := &Session{
				From:     from,
				To:       to,
				Step:     "from",
				Features: geocodeResp.Features,
			}
			h.userSessions[chatID] = session
			h.showLocationOptions(bot, chatID, "from", geocodeResp.Features)
			return
		}

		feature := geocodeResp.Features[0]
		fromLoc = &geo.Location{
			Longitude: feature.Center[0],
			Latitude:  feature.Center[1],
			PlaceName: feature.PlaceName,
		}
	}

	if geo.IsCoordinates(to) {
		toLoc, err = geo.ParseCoordinates(to)
		if err != nil {
			msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Помилка координат кінця: %v", err))
			bot.Send(msg)
			return
		}
	} else {
		geocodeResp, err := h.mapboxClient.Geocode(to)
		if err != nil {
			msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Помилка пошуку адреси кінця: %v", err))
			bot.Send(msg)
			return
		}

		if len(geocodeResp.Features) > 1 {
			session := &Session{
				From:         from,
				FromLocation: fromLoc,
				To:           to,
				Step:         "to",
				Features:     geocodeResp.Features,
			}
			h.userSessions[chatID] = session
			h.showLocationOptions(bot, chatID, "to", geocodeResp.Features)
			return
		}

		feature := geocodeResp.Features[0]
		toLoc = &geo.Location{
			Longitude: feature.Center[0],
			Latitude:  feature.Center[1],
			PlaceName: feature.PlaceName,
		}
	}

	h.calculateAndSendRoute(bot, chatID, fromLoc, toLoc)
}

func (h *RouteHandler) showLocationOptions(bot *tgbotapi.BotAPI, chatID int64, step string, features []mapbox.Feature) {
	text := "Знайдено кілька варіантів. Оберіть потрібний:\n\n"

	var keyboard [][]tgbotapi.InlineKeyboardButton

	for i, feature := range features {
		if i >= 5 {
			break
		}

		text += fmt.Sprintf("%d. %s\n", i+1, feature.PlaceName)

		callbackData := fmt.Sprintf("%s:%d", step, i)
		button := tgbotapi.NewInlineKeyboardButtonData(
			fmt.Sprintf("%d. %s", i+1, truncateString(feature.PlaceName, 40)),
			callbackData,
		)
		keyboard = append(keyboard, []tgbotapi.InlineKeyboardButton{button})
	}

	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(keyboard...)
	bot.Send(msg)
}

func (h *RouteHandler) HandleCallback(bot *tgbotapi.BotAPI, callback *tgbotapi.CallbackQuery) {
	chatID := callback.Message.Chat.ID
	session, exists := h.userSessions[chatID]
	if !exists {
		bot.Send(tgbotapi.NewCallback(callback.ID, "Сесія втрачена. Почніть заново."))
		return
	}

	parts := strings.Split(callback.Data, ":")
	if len(parts) != 2 {
		return
	}

	step := parts[0]
	var index int
	fmt.Sscanf(parts[1], "%d", &index)

	if index >= len(session.Features) {
		bot.Send(tgbotapi.NewCallback(callback.ID, "Помилка вибору"))
		return
	}

	feature := session.Features[index]
	location := &geo.Location{
		Longitude: feature.Center[0],
		Latitude:  feature.Center[1],
		PlaceName: feature.PlaceName,
	}

	bot.Send(tgbotapi.NewCallback(callback.ID, "Обрано"))

	if step == "from" {
		session.FromLocation = location
		h.userSessions[chatID] = session

		statusMsg := tgbotapi.NewMessage(chatID, "Обробка кінцевої точки... 🔄")
		bot.Send(statusMsg)

		if geo.IsCoordinates(session.To) {
			toLoc, err := geo.ParseCoordinates(session.To)
			if err != nil {
				msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Помилка координат: %v", err))
				bot.Send(msg)
				delete(h.userSessions, chatID)
				return
			}
			h.calculateAndSendRoute(bot, chatID, session.FromLocation, toLoc)
			delete(h.userSessions, chatID)
		} else {
			geocodeResp, err := h.mapboxClient.Geocode(session.To)
			if err != nil {
				msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Помилка пошуку кінцевої адреси: %v", err))
				bot.Send(msg)
				delete(h.userSessions, chatID)
				return
			}

			if len(geocodeResp.Features) > 1 {
				session.Step = "to"
				session.Features = geocodeResp.Features
				h.userSessions[chatID] = session
				h.showLocationOptions(bot, chatID, "to", geocodeResp.Features)
			} else {
				feature := geocodeResp.Features[0]
				toLoc := &geo.Location{
					Longitude: feature.Center[0],
					Latitude:  feature.Center[1],
					PlaceName: feature.PlaceName,
				}
				h.calculateAndSendRoute(bot, chatID, session.FromLocation, toLoc)
				delete(h.userSessions, chatID)
			}
		}
	} else if step == "to" {
		session.ToLocation = location
		h.calculateAndSendRoute(bot, chatID, session.FromLocation, session.ToLocation)
		delete(h.userSessions, chatID)
	}
}

func (h *RouteHandler) calculateAndSendRoute(bot *tgbotapi.BotAPI, chatID int64, from, to *geo.Location) {
	directions, err := h.mapboxClient.GetDirections(from.Longitude, from.Latitude, to.Longitude, to.Latitude)
	if err != nil {
		msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("Помилка розрахунку маршруту: %v", err))
		bot.Send(msg)
		return
	}

	route := directions.Routes[0]
	distanceKm := route.Distance / 1000
	durationMin := route.Duration / 60

	text := fmt.Sprintf("🚗 Маршрут побудовано!\n\n"+
		"📍 Від: %s\n"+
		"📍 До: %s\n\n"+
		"📏 Відстань: %.2f км\n"+
		"⏱ Час у дорозі: %.0f хв (%.1f год)\n",
		from.PlaceName, to.PlaceName, distanceKm, durationMin, durationMin/60)

	msg := tgbotapi.NewMessage(chatID, text)
	bot.Send(msg)

	mapURL := h.mapboxClient.GetStaticMapURL(from.Longitude, from.Latitude, to.Longitude, to.Latitude)

	photoMsg := tgbotapi.NewPhoto(chatID, tgbotapi.FileURL(mapURL))
	photoMsg.Caption = "🗺 Карта маршруту"
	bot.Send(photoMsg)
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
