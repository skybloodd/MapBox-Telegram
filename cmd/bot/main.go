package main

import (
	"log"
	"route-bot/internal/bot/handlers"
	"route-bot/pkg/config"
	"route-bot/pkg/logger"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Помилка завантаження конфігурації: %v", err)
	}

	appLogger := logger.New()
	appLogger.Info("Запуск бота...")

	bot, err := tgbotapi.NewBotAPI(cfg.TelegramToken)
	if err != nil {
		appLogger.Error("Помилка створення бота: %v", err)
		log.Fatal(err)
	}

	bot.Debug = false
	appLogger.Info("Авторизовано як @%s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	routeHandler := handlers.NewRouteHandler(cfg.MapboxToken, appLogger)

	for update := range updates {
		if update.Message == nil && update.CallbackQuery == nil {
			continue
		}

		if update.CallbackQuery != nil {
			routeHandler.HandleCallback(bot, update.CallbackQuery)
			continue
		}

		appLogger.Info("Отримано повідомлення від @%s: %s",
			update.Message.From.UserName,
			update.Message.Text)

		routeHandler.Handle(bot, update.Message)
	}
}
