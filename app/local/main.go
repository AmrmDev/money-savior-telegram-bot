// Command local runs the bot with long polling, for development. Production
// uses the webhook in app/lambda; a bot with an active webhook refuses
// polling, so point this at a separate development bot.
package main

import (
	"context"
	"log/slog"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"money-savior-telegram-bot/app/src/bootstrap"
)

func main() {
	ctx := context.Background()

	app, err := bootstrap.New(ctx)
	if err != nil {
		slog.Default().Error("start bot", slog.String("error", err.Error()))
		os.Exit(1)
	}

	app.Logger.Info("bot started",
		slog.String("bot", app.Bot.Self.UserName),
		slog.String("mode", "polling"),
		slog.String("table", app.Table),
		slog.String("log_level", app.LogLevel),
	)

	updates := app.Bot.GetUpdatesChan(tgbotapi.NewUpdate(0))
	for update := range updates {
		app.Handler.Handle(ctx, update)
	}
}
