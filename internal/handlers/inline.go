package handlers

import (
	"context"
	"fmt"
	"log"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/madeinheaven91/sohra_bot/common/dict"
	"github.com/madeinheaven91/sohra_bot/internal/entities"
	"github.com/madeinheaven91/sohra_bot/internal/usecases"
)

type InlineHandler struct {
	usecase *usecases.MemeUsecase
}

func NewInlineHandler(usecase *usecases.MemeUsecase) *InlineHandler {
	return &InlineHandler{usecase: usecase}
}

func (h *InlineHandler) Handle(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.InlineQuery == nil {
		return
	}
	query := update.InlineQuery
	userID := query.From.ID
	lang := query.From.LanguageCode

	memes, err := h.usecase.SearchMemes(userID, query.Query)
	if err != nil {
		log.Printf("SearchMemes error for user %d: %v", userID, err)
		return
	}

	var results []models.InlineQueryResult
	if len(memes) == 0 {
		results = []models.InlineQueryResult{
			&models.InlineQueryResultArticle{
				ID:    "no_results",
				Title: dict.G(lang, dict.ErrMemesNotFound),
				InputMessageContent: &models.InputTextMessageContent{
					MessageText: dict.G(lang, dict.ErrMemesNotFound),
				},
			},
		}
	} else {
		results = make([]models.InlineQueryResult, 0, len(memes))
		for _, m := range memes {
			if result := buildInlineResult(m); result != nil {
				results = append(results, result)
			}
		}
	}

	_, _ = b.AnswerInlineQuery(ctx, &bot.AnswerInlineQueryParams{
		InlineQueryID: query.ID,
		Results:       results,
		CacheTime:     1,
		IsPersonal:    true,
	})
}

func buildInlineResult(m entities.Meme) models.InlineQueryResult {
	id := fmt.Sprintf("%d", m.ID)
	kb := saveKeyboard(id, m.Keywords)
	switch m.MediaType {
	case "photo":
		return &models.InlineQueryResultCachedPhoto{
			ID:          id,
			PhotoFileID: m.FileID,
			Title:       m.Keywords,
			ReplyMarkup: kb,
		}
	case "video", "video_note":
		return &models.InlineQueryResultCachedVideo{
			ID:          id,
			VideoFileID: m.FileID,
			Title:       m.Keywords,
			ReplyMarkup: kb,
		}
	case "animation":
		return &models.InlineQueryResultCachedGif{
			ID:          id,
			GifFileID:   m.FileID,
			Title:       m.Keywords,
			ReplyMarkup: kb,
		}
	case "sticker":
		return &models.InlineQueryResultCachedSticker{
			ID:            id,
			StickerFileID: m.FileID,
			ReplyMarkup:   kb,
		}
	case "voice":
		return &models.InlineQueryResultCachedVoice{
			ID:          id,
			VoiceFileID: m.FileID,
			Title:       m.Keywords,
			ReplyMarkup: kb,
		}
	case "audio":
		return &models.InlineQueryResultCachedAudio{
			ID:          id,
			AudioFileID: m.FileID,
			ReplyMarkup: kb,
		}
	default: // "document", "video_note", unknown
		return &models.InlineQueryResultCachedDocument{
			ID:             id,
			DocumentFileID: m.FileID,
			Title:          m.Keywords,
			ReplyMarkup:    kb,
		}
	}
}

func saveKeyboard(memeID string, memeKeywords string) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			// Save button
			{{Text: fmt.Sprintf("❤️ (%s)", memeKeywords), CallbackData: "save_meme:" + memeID}},
		},
	}
}
