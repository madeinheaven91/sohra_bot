package handlers

import (
	"context"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/madeinheaven91/sohra_bot/common/dict"
)

func mainKB(lang string) *models.ReplyKeyboardMarkup {
    return &models.ReplyKeyboardMarkup{
        Keyboard: [][]models.KeyboardButton{
            {
                {Text: dict.G(lang, dict.KbHelp)},
                {Text: dict.G(lang, dict.KbMyMemes)},
            },
        },
        ResizeKeyboard: true,
    }
}

func HandleStart(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.Chat.Type != "private" {
		return
	}
	lang := update.Message.From.LanguageCode
	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        dict.G(lang, dict.Start),
		ReplyMarkup: mainKB(lang),
	})
}

func HandleShowHelp(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.Chat.Type != "private" {
		return
	}
	lang := update.Message.From.LanguageCode
	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   dict.G(lang, dict.Help),
		ReplyMarkup: mainKB(lang),
	})
}
