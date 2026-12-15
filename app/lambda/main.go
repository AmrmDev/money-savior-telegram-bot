// Command lambda is the production entrypoint: Telegram calls it through a
// Lambda Function URL or an HTTP API (payload format 2.0) and each invocation
// handles exactly one update. The bot is wired once, outside the handler, so
// warm invocations reuse it.
package main

import (
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"money-savior-telegram-bot/app/src/adapter/webhook"
	"money-savior-telegram-bot/app/src/bootstrap"
	"money-savior-telegram-bot/app/src/infra/config"
)

var hook *webhook.Webhook

func init() {
	cfg, err := config.Load()
	if err != nil {
		fatal("load config", err)
	}
	if cfg.WebhookSecret == "" {
		fatal("load config", errMissingSecret)
	}

	app, err := bootstrap.NewWithConfig(context.Background(), cfg)
	if err != nil {
		fatal("wire bot", err)
	}

	hook = webhook.New(cfg.WebhookSecret, app.Handler, app.Logger)
	app.Logger.Info("bot started",
		slog.String("bot", app.Bot.Self.UserName),
		slog.String("mode", "webhook"),
		slog.String("table", app.Table),
		slog.String("log_level", app.LogLevel),
	)
}

var errMissingSecret = errors.New("environment variable TELEGRAM_WEBHOOK_SECRET not defined")

func handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	body := []byte(req.Body)
	if req.IsBase64Encoded {
		decoded, err := base64.StdEncoding.DecodeString(req.Body)
		if err != nil {
			// Authenticated or not, a body we cannot decode is not worth a
			// Telegram retry. The secret check below still runs first for
			// anything decodable; here we simply drop it.
			return response(http.StatusOK), nil
		}
		body = decoded
	}

	status := hook.Handle(ctx, webhook.Request{
		Method:  req.RequestContext.HTTP.Method,
		Headers: req.Headers,
		Body:    body,
	})
	return response(status), nil
}

func response(status int) events.APIGatewayV2HTTPResponse {
	return events.APIGatewayV2HTTPResponse{StatusCode: status}
}

func fatal(msg string, err error) {
	slog.Default().Error(msg, slog.String("error", err.Error()))
	os.Exit(1)
}

func main() {
	lambda.Start(handle)
}
