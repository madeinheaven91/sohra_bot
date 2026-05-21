package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/madeinheaven91/sohra_bot/common/dict"
	"github.com/madeinheaven91/sohra_bot/internal/usecases"
)

const SaveCallbackPrefix = "save_meme:"

type SaveCallbackHandler struct {
	usecase *usecases.MemeUsecase
}

func NewSaveCallbackHandler(usecase *usecases.MemeUsecase) *SaveCallbackHandler {
	return &SaveCallbackHandler{usecase: usecase}
}

func (h *SaveCallbackHandler) Handle(ctx context.Context, b *bot.Bot, update *models.Update) {
	cb := update.CallbackQuery
	if cb == nil {
		return
	}

	lang := cb.From.LanguageCode
	rawID := strings.TrimPrefix(cb.Data, SaveCallbackPrefix)
	memeID, err := strconv.ParseUint(rawID, 10, 64)
	if err != nil {
		log.Printf("SaveCallback: invalid meme id %q: %v", rawID, err)
		answer(ctx, b, cb.ID, dict.G(lang, dict.ErrInvalid))
		return
	}

	userID := cb.From.ID
	err = h.usecase.CopyMeme(userID, uint(memeID))
	if err != nil {
		var dupErr *usecases.ErrDuplicateMeme
		if errors.As(err, &dupErr) {
			answer(ctx, b, cb.ID, fmt.Sprintf(dict.G(lang, dict.ErrMemeExists), dupErr.Keywords))
		} else {
			log.Printf("SaveCallback CopyMeme error for user %d: %v", userID, err)
			answer(ctx, b, cb.ID, dict.G(lang, dict.ErrSaveFail))
		}
		return
	}

	answer(ctx, b, cb.ID, dict.G(lang, dict.Save))
}

func answer(ctx context.Context, b *bot.Bot, callbackID, text string) {
	_, _ = b.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: callbackID,
		Text:            text,
		ShowAlert:       false,
	})
}
