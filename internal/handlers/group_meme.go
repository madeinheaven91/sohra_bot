package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/madeinheaven91/sohra_bot/common/dict"
	"github.com/madeinheaven91/sohra_bot/internal/usecases"
)

type GroupMemeHandler struct {
	usecase     *usecases.MemeUsecase
	botUsername string
}

func NewGroupMemeHandler(usecase *usecases.MemeUsecase, botUsername string) *GroupMemeHandler {
	return &GroupMemeHandler{usecase: usecase, botUsername: botUsername}
}

func (h *GroupMemeHandler) Handle(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	msg := update.Message
	if msg.Chat.Type != "group" && msg.Chat.Type != "supergroup" {
		return
	}
	if msg.ReplyToMessage == nil {
		return
	}

	keywords := h.extractKeywords(msg)
	if keywords == "" {
		return
	}

	fileID, mediaType := extractMedia(msg.ReplyToMessage)
	if fileID == "" {
		return
	}

	userID := msg.From.ID
	lang := msg.From.LanguageCode

	_, err := h.usecase.AddMeme(userID, fileID, mediaType, keywords)
	if err != nil {
		var dupErr *usecases.ErrDuplicateMeme
		if errors.As(err, &dupErr) {
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:          msg.Chat.ID,
				Text:            fmt.Sprintf(dict.G(lang, dict.ErrMemeExists), dupErr.Keywords),
				ReplyParameters: &models.ReplyParameters{MessageID: msg.ID},
			})
		} else {
			log.Printf("GroupMemeHandler AddMeme error for user %d: %v", userID, err)
			_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID:          msg.Chat.ID,
				Text:            dict.G(lang, dict.ErrSaveFail),
				ReplyParameters: &models.ReplyParameters{MessageID: msg.ID},
			})
		}
		return
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:          msg.Chat.ID,
		Text:            fmt.Sprintf(dict.G(lang, dict.SaveSuccess), keywords),
		ReplyParameters: &models.ReplyParameters{MessageID: msg.ID},
	})
}

// extractKeywords strips the bot mention from the message text and returns the remaining keywords.
// Returns empty string if the bot is not mentioned.
func (h *GroupMemeHandler) extractKeywords(msg *models.Message) string {
	text := msg.Text
	if text == "" {
		text = msg.Caption
	}
	if text == "" {
		return ""
	}

	mention := "@" + h.botUsername
	for _, e := range msg.Entities {
		if e.Type != "mention" {
			continue
		}
		runes := []rune(text)
		entityText := string(runes[e.Offset : e.Offset+e.Length])
		if !strings.EqualFold(entityText, mention) {
			continue
		}
		// Remove the mention and collapse any leftover whitespace around it
		before := strings.TrimRight(string(runes[:e.Offset]), " \t")
		after := strings.TrimLeft(string(runes[e.Offset+e.Length:]), " \t")
		keywords := strings.TrimSpace(before + " " + after)
		if keywords == "" {
			return ""
		}
		return keywords
	}
	return ""
}
