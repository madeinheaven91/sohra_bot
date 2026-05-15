package handlers

import (
	"context"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

var mainKeyboard = &models.ReplyKeyboardMarkup{
	Keyboard: [][]models.KeyboardButton{
		{
			{Text: "Help"},
			{Text: "My memes"},
		},
	},
	ResizeKeyboard: true,
}

func HandleStart(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.Chat.Type != "private" {
		return
	}
	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        startMessage,
		ReplyMarkup: mainKeyboard,
	})
}

func HandleShowHelp(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.Chat.Type != "private" {
		return
	}
	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   helpMessage,
	})
}

const startMessage = `
Welcome! 👋

Just send me a picture, video or audio and I will save it for you to use later!

To search for a saved meme, start typing @hvnsohra_bot and a search query, then select your desired meme from the list.

You can also add me to a group for you to add new memes easier! Just give me an access to messages, reply to a funny picture, enter meme's description and mention me.
`

const helpMessage = `
Just send me a picture, video or audio and I will save it for you to use later!

To search for a saved meme, start typing @hvnsohra_bot and a search query, then select your desired meme from the list.

You can also add me to a group for you to add new memes easier! Just give me an access to messages, reply to a funny picture, enter meme's description and mention me.
`
