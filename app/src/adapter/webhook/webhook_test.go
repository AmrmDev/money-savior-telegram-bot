package webhook

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type fakeHandler struct {
	updates []tgbotapi.Update
}

func (f *fakeHandler) Handle(_ context.Context, update tgbotapi.Update) {
	f.updates = append(f.updates, update)
}

func newWebhook(secret string) (*Webhook, *fakeHandler) {
	handler := &fakeHandler{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(secret, handler, logger), handler
}

func post(secret, body string) Request {
	return Request{
		Method:  http.MethodPost,
		Headers: map[string]string{"X-Telegram-Bot-Api-Secret-Token": secret},
		Body:    []byte(body),
	}
}

func TestHandle_ValidSecretForwardsUpdate(t *testing.T) {
	hook, handler := newWebhook("s3cret")

	status := hook.Handle(context.Background(), post("s3cret", `{"update_id":42}`))

	if status != http.StatusOK {
		t.Errorf("expected 200, got %d", status)
	}
	if len(handler.updates) != 1 || handler.updates[0].UpdateID != 42 {
		t.Errorf("expected update 42 forwarded, got %+v", handler.updates)
	}
}

func TestHandle_WrongSecretIsRejected(t *testing.T) {
	hook, handler := newWebhook("s3cret")

	for _, secret := range []string{"wrong", "", "s3cret-but-longer"} {
		if status := hook.Handle(context.Background(), post(secret, `{"update_id":1}`)); status != http.StatusUnauthorized {
			t.Errorf("secret %q: expected 401, got %d", secret, status)
		}
	}
	if len(handler.updates) != 0 {
		t.Errorf("no update should be forwarded, got %d", len(handler.updates))
	}
}

func TestHandle_MissingConfiguredSecretFailsClosed(t *testing.T) {
	hook, handler := newWebhook("")

	if status := hook.Handle(context.Background(), post("", `{"update_id":1}`)); status != http.StatusUnauthorized {
		t.Errorf("expected 401 when no secret is configured, got %d", status)
	}
	if len(handler.updates) != 0 {
		t.Errorf("no update should be forwarded, got %d", len(handler.updates))
	}
}

func TestHandle_HeaderNameCaseDoesNotMatter(t *testing.T) {
	hook, handler := newWebhook("s3cret")
	req := Request{
		Method:  http.MethodPost,
		Headers: map[string]string{"x-TELEGRAM-bot-api-secret-token": "s3cret"},
		Body:    []byte(`{"update_id":7}`),
	}

	if status := hook.Handle(context.Background(), req); status != http.StatusOK {
		t.Errorf("expected 200, got %d", status)
	}
	if len(handler.updates) != 1 {
		t.Errorf("expected the update forwarded, got %d", len(handler.updates))
	}
}

func TestHandle_InvalidJSONStillAnswers200(t *testing.T) {
	hook, handler := newWebhook("s3cret")

	// A non-200 would make Telegram resend the update, which could register
	// an expense twice. Authenticated garbage is dropped with a 200.
	if status := hook.Handle(context.Background(), post("s3cret", "not json")); status != http.StatusOK {
		t.Errorf("expected 200, got %d", status)
	}
	if len(handler.updates) != 0 {
		t.Errorf("nothing should be forwarded, got %d", len(handler.updates))
	}
}

func TestHandle_OnlyPostIsAccepted(t *testing.T) {
	hook, handler := newWebhook("s3cret")
	req := post("s3cret", `{"update_id":1}`)
	req.Method = http.MethodGet

	if status := hook.Handle(context.Background(), req); status != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", status)
	}
	if len(handler.updates) != 0 {
		t.Errorf("nothing should be forwarded, got %d", len(handler.updates))
	}
}
