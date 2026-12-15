// Package webhook adapts an HTTP request from Telegram to the update handler.
// It knows nothing about Lambda or API Gateway: the entrypoint translates the
// platform event into a Request and this package decides the status code.
package webhook

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// SecretHeader is where Telegram sends the secret_token given to setWebhook.
const SecretHeader = "x-telegram-bot-api-secret-token"

// UpdateHandler processes one Telegram update. handler.Handler satisfies it.
type UpdateHandler interface {
	Handle(ctx context.Context, update tgbotapi.Update)
}

// Request is the transport-neutral view of one webhook call.
type Request struct {
	Method  string
	Headers map[string]string // keys in any case
	Body    []byte
}

// Webhook validates the Telegram secret and forwards updates to the handler.
type Webhook struct {
	secret  string
	handler UpdateHandler
	logger  *slog.Logger
}

// New builds a webhook. An empty secret fails closed: every call is rejected,
// so a missing TELEGRAM_WEBHOOK_SECRET can never leave the endpoint open.
func New(secret string, handler UpdateHandler, logger *slog.Logger) *Webhook {
	if logger == nil {
		logger = slog.Default()
	}
	return &Webhook{secret: secret, handler: handler, logger: logger}
}

// Handle returns the HTTP status code to answer Telegram with.
//
// Once the secret checks out the answer is always 200, even for a body that
// does not parse: a non-200 makes Telegram resend the update, and a resent
// expense could be registered twice.
func (w *Webhook) Handle(ctx context.Context, req Request) int {
	if !strings.EqualFold(req.Method, http.MethodPost) {
		return http.StatusMethodNotAllowed
	}
	if !w.authorized(req.Headers) {
		w.logger.WarnContext(ctx, "webhook rejected", slog.String("reason", "invalid secret"))
		return http.StatusUnauthorized
	}

	var update tgbotapi.Update
	if err := json.Unmarshal(req.Body, &update); err != nil {
		w.logger.WarnContext(ctx, "webhook body ignored", slog.String("reason", "invalid json"))
		return http.StatusOK
	}

	w.handler.Handle(ctx, update)
	return http.StatusOK
}

func (w *Webhook) authorized(headers map[string]string) bool {
	if w.secret == "" {
		return false
	}
	got := ""
	for name, value := range headers {
		if strings.EqualFold(name, SecretHeader) {
			got = value
			break
		}
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(w.secret)) == 1
}
