package handlers

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"sync"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/madeinheaven91/sohra_bot/common/dict"
	"github.com/madeinheaven91/sohra_bot/internal/usecases"
)

type pendingMeme struct {
	fileID    string
	mediaType string
}

type DMMemeHandler struct {
	usecase *usecases.MemeUsecase
	pending sync.Map // int64 userID -> pendingMeme
}

func NewDMMemeHandler(usecase *usecases.MemeUsecase) *DMMemeHandler {
	return &DMMemeHandler{usecase: usecase}
}

func (h *DMMemeHandler) Handle(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	msg := update.Message
	if msg.Chat.Type != "private" {
		return
	}

	userID := msg.From.ID
	lang := msg.From.LanguageCode

	// If user has a pending file and sends text — save the meme
	if msg.Text != "" {
		if raw, ok := h.pending.LoadAndDelete(userID); ok {
			p := raw.(pendingMeme)
			_, err := h.usecase.AddMeme(userID, p.fileID, p.mediaType, msg.Text)
			if err != nil {
				var dupErr *usecases.ErrDuplicateMeme
				if errors.As(err, &dupErr) {
					_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
						ChatID: msg.Chat.ID,
						Text:   fmt.Sprintf(dict.G(lang, dict.ErrMemeExists), dupErr.Keywords),
					})
				} else {
					log.Printf("AddMeme error for user %d: %v", userID, err)
					_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
						ChatID: msg.Chat.ID,
						Text:   dict.G(lang, dict.ErrSaveFail),
					})
				}
				return
			}
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:    msg.Chat.ID,
				Text: fmt.Sprintf(dict.G(lang, dict.SaveSuccess), html.EscapeString(msg.Text)),
				ParseMode: models.ParseModeHTML,
			})
			return
		}
	}

	// Otherwise check for a media file
	fileID, mediaType := extractMedia(msg)
	if fileID == "" {
		return
	}

	h.pending.Store(userID, pendingMeme{fileID: fileID, mediaType: mediaType})
	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: msg.Chat.ID,
		Text:   dict.G(lang, dict.AskTitle),
	})
}

func extractMedia(msg *models.Message) (fileID, mediaType string) {
	if len(msg.Photo) > 0 {
		return msg.Photo[len(msg.Photo)-1].FileID, "photo"
	}
	if msg.Video != nil {
		return msg.Video.FileID, "video"
	}
	if msg.Animation != nil {
		return msg.Animation.FileID, "animation"
	}
	if msg.Sticker != nil {
		return msg.Sticker.FileID, "sticker"
	}
	if msg.Document != nil {
		return msg.Document.FileID, "document"
	}
	if msg.Voice != nil {
		return msg.Voice.FileID, "voice"
	}
	if msg.Audio != nil {
		return msg.Audio.FileID, "audio"
	}
	if msg.VideoNote != nil {
		return msg.VideoNote.FileID, "video_note"
	}
	return "", ""
}
