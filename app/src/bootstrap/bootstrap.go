// Package bootstrap is the composition root shared by every entrypoint
// (local polling and the Lambda webhook), so both run exactly the same bot.
package bootstrap

import (
	"context"
	"fmt"
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"money-savior-telegram-bot/app/src/adapter/controller"
	"money-savior-telegram-bot/app/src/adapter/handler"
	"money-savior-telegram-bot/app/src/core/usecase"
	infraaws "money-savior-telegram-bot/app/src/infra/aws"
	"money-savior-telegram-bot/app/src/infra/aws/repository"
	"money-savior-telegram-bot/app/src/infra/config"
	"money-savior-telegram-bot/app/src/infra/groq"
	infrahttp "money-savior-telegram-bot/app/src/infra/http"
	"money-savior-telegram-bot/app/src/infra/id"
	"money-savior-telegram-bot/app/src/infra/logger"
)

// App is a fully wired bot, ready to receive updates from any transport.
type App struct {
	Handler  *handler.Handler
	Bot      *tgbotapi.BotAPI
	Logger   *slog.Logger
	Table    string
	LogLevel string
}

// New loads the configuration and wires every dependency.
func New(ctx context.Context) (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	return NewWithConfig(ctx, cfg)
}

// NewWithConfig wires the bot from an already loaded configuration.
func NewWithConfig(ctx context.Context, cfg config.Config) (*App, error) {
	log := logger.New(cfg.LogLevel, cfg.LogFormat, cfg.TelegramToken, cfg.GroqAPIKey, cfg.WebhookSecret)
	slog.SetDefault(log)

	bot, err := tgbotapi.NewBotAPI(cfg.TelegramToken)
	if err != nil {
		return nil, fmt.Errorf("create bot: %w", err)
	}

	dynamoClient, err := infraaws.NewDynamoClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("create dynamo client: %w", err)
	}

	sender := infrahttp.NewTelegramSender(bot)
	expenseRepository := repository.NewExpenseRepository(dynamoClient, cfg.TableName)

	registerExpense := usecase.NewRegisterExpense(expenseRepository, id.NewExpenseIDGenerator())
	queryExpenses := usecase.NewQueryExpenses(expenseRepository)

	queryController := controller.NewQueryExpensesController(queryExpenses, sender)
	voiceController := controller.NewVoiceController(
		infrahttp.NewTelegramAudioDownloader(bot),
		groq.NewTranscriber(cfg.GroqAPIKey),
		groq.NewIntentParser(cfg.GroqAPIKey),
		queryController,
		sender,
	)
	confirmController := controller.NewConfirmExpenseController(registerExpense, sender)

	h := handler.NewHandler(
		controller.NewStartController(sender),
		controller.NewHelpController(sender),
		controller.NewRegisterExpenseController(registerExpense, sender),
		queryController,
		voiceController,
		confirmController,
		cfg.AllowedUserID,
		log,
	)

	return &App{
		Handler:  h,
		Bot:      bot,
		Logger:   log,
		Table:    cfg.TableName,
		LogLevel: cfg.LogLevel,
	}, nil
}
