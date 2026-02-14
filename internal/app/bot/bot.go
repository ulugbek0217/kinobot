package bot

import (
	"context"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/ulugbek0217/kinobot/internal/app"
)

type BotHandlers struct {
	app *app.App
}

func NewHandlers(app *app.App) *BotHandlers {
	return &BotHandlers{
		app: app,
	}
}

func (h *BotHandlers) Options() []bot.Option {
	opts := []bot.Option{
		bot.WithDefaultHandler(h.SayHello),
	}

	return opts
}

func (h *BotHandlers) Register(b *bot.Bot) {

}

func (h *BotHandlers) SayHello(ctx context.Context, b *bot.Bot, update *models.Update) {
	b.SendMessage(
		ctx,
		&bot.SendMessageParams{
			ChatID: update.Message.From.ID,
			Text:   "Hello",
		},
	)
}
