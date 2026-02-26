package kbot

import (
	"context"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (h *BotHandlers) DefaultHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	_, err := b.SendMessage(
		ctx,
		&bot.SendMessageParams{
			ChatID: update.Message.From.ID,
			Text:   "Didn't match any command, please use buttons or commands",
		},
	)

	if err != nil {
		h.logger.Warn().Msgf("error sending message to user with id: %d; error: %v", update.Message.From.ID, err)
	}
}

func (h *BotHandlers) Start(ctx context.Context, b *bot.Bot, update *models.Update) {
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.From.ID,
		Text:   "Start command received",
	})

	if err != nil {
		h.logger.Warn().Msgf("error sending message to user with id: %d; error: %v", update.Message.From.ID, err)
	}
}
