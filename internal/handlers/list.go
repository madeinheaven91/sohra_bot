package handlers

import (
	"context"
	"fmt"
	"html"
	"log"
	"math"
	"strconv"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/madeinheaven91/sohra_bot/internal/entities"
	"github.com/madeinheaven91/sohra_bot/internal/usecases"
)

const (
	listPageSize     = 10
	ListPagePrefix   = "list_page:"
	ListViewPrefix   = "list_view:"
	ListBackPrefix   = "list_back:"
	ListDeletePrefix      = "list_delete"
	ListDeleteMemePrefix  = "list_delete_meme:"
)

type ListHandler struct {
	usecase *usecases.MemeUsecase
}

func NewListHandler(usecase *usecases.MemeUsecase) *ListHandler {
	return &ListHandler{usecase: usecase}
}

func (h *ListHandler) HandleShowList(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.Chat.Type != "private" {
		return
	}
	h.sendListPage(ctx, b, update.Message.Chat.ID, update.Message.From.ID, 0)
}

func (h *ListHandler) HandlePageCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	cb := update.CallbackQuery
	if cb == nil {
		return
	}
	page, err := strconv.Atoi(strings.TrimPrefix(cb.Data, ListPagePrefix))
	if err != nil {
		answer(ctx, b, cb.ID, "")
		return
	}

	memes, total, err := h.usecase.ListMemes(cb.From.ID, page, listPageSize)
	if err != nil {
		log.Printf("ListMemes error: %v", err)
		answer(ctx, b, cb.ID, "")
		return
	}

	msg := cbMessage(cb)
	if msg == nil {
		answer(ctx, b, cb.ID, "")
		return
	}

	_, _ = b.EditMessageText(ctx, &bot.EditMessageTextParams{
		ChatID:      msg.Chat.ID,
		MessageID:   msg.ID,
		Text:        formatListText(memes, page, total),
		ParseMode:   models.ParseModeHTML,
		ReplyMarkup: listKeyboard(memes, page, total),
	})
	answer(ctx, b, cb.ID, "")
}

func (h *ListHandler) HandleViewCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	cb := update.CallbackQuery
	if cb == nil {
		return
	}

	parts := strings.SplitN(strings.TrimPrefix(cb.Data, ListViewPrefix), ":", 2)
	if len(parts) != 2 {
		answer(ctx, b, cb.ID, "")
		return
	}
	memeID, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		answer(ctx, b, cb.ID, "")
		return
	}
	page, err := strconv.Atoi(parts[1])
	if err != nil {
		answer(ctx, b, cb.ID, "")
		return
	}

	meme, err := h.usecase.GetMeme(uint(memeID))
	if err != nil {
		log.Printf("GetMeme error: %v", err)
		answer(ctx, b, cb.ID, "")
		return
	}

	msg := cbMessage(cb)
	if msg == nil {
		answer(ctx, b, cb.ID, "")
		return
	}

	_, _ = b.DeleteMessage(ctx, &bot.DeleteMessageParams{
		ChatID:    msg.Chat.ID,
		MessageID: msg.ID,
	})

	backKb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				// Go back button
				{Text: "⬅️", CallbackData: ListBackPrefix + strconv.Itoa(page)},
				// Delete button
				{Text: "💔", CallbackData: fmt.Sprintf("%s%d:%d", ListDeleteMemePrefix, meme.ID, page)},

			},
		},
	}
	sendMeme(ctx, b, msg.Chat.ID, meme, backKb)
	answer(ctx, b, cb.ID, "")
}

func (h *ListHandler) HandleDeleteCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	cb := update.CallbackQuery
	if cb == nil {
		return
	}
	msg := cbMessage(cb)
	if msg == nil {
		answer(ctx, b, cb.ID, "")
		return
	}
	_, _ = b.DeleteMessage(ctx, &bot.DeleteMessageParams{
		ChatID:    msg.Chat.ID,
		MessageID: msg.ID,
	})
	answer(ctx, b, cb.ID, "")
}

func (h *ListHandler) HandleDeleteMemeCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	cb := update.CallbackQuery
	if cb == nil {
		return
	}

	parts := strings.SplitN(strings.TrimPrefix(cb.Data, ListDeleteMemePrefix), ":", 2)
	if len(parts) != 2 {
		answer(ctx, b, cb.ID, "")
		return
	}
	memeID, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		answer(ctx, b, cb.ID, "")
		return
	}
	page, err := strconv.Atoi(parts[1])
	if err != nil {
		answer(ctx, b, cb.ID, "")
		return
	}

	msg := cbMessage(cb)

	if err := h.usecase.DeleteMeme(cb.From.ID, uint(memeID)); err != nil {
		log.Printf("DeleteMeme error for user %d: %v", cb.From.ID, err)
		answer(ctx, b, cb.ID, "Failed to delete meme.")
		return
	}

	if msg != nil {
		_, _ = b.DeleteMessage(ctx, &bot.DeleteMessageParams{
			ChatID:    msg.Chat.ID,
			MessageID: msg.ID,
		})
		h.sendListPage(ctx, b, msg.Chat.ID, cb.From.ID, page)
	}
	answer(ctx, b, cb.ID, "")
}

func (h *ListHandler) HandleBackCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	cb := update.CallbackQuery
	if cb == nil {
		return
	}

	page, err := strconv.Atoi(strings.TrimPrefix(cb.Data, ListBackPrefix))
	if err != nil {
		answer(ctx, b, cb.ID, "")
		return
	}

	msg := cbMessage(cb)
	if msg == nil {
		answer(ctx, b, cb.ID, "")
		return
	}

	_, _ = b.DeleteMessage(ctx, &bot.DeleteMessageParams{
		ChatID:    msg.Chat.ID,
		MessageID: msg.ID,
	})

	h.sendListPage(ctx, b, msg.Chat.ID, cb.From.ID, page)
	answer(ctx, b, cb.ID, "")
}

func (h *ListHandler) sendListPage(ctx context.Context, b *bot.Bot, chatID any, userID int64, page int) {
	memes, total, err := h.usecase.ListMemes(userID, page, listPageSize)
	if err != nil {
		log.Printf("ListMemes error: %v", err)
		return
	}

	if total == 0 {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   "You have no saved memes yet.",
		})
		return
	}

	_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      chatID,
		Text:        formatListText(memes, page, total),
		ParseMode:   models.ParseModeHTML,
		ReplyMarkup: listKeyboard(memes, page, total),
	})
}

func formatListText(memes []entities.Meme, page int, total int64) string {
	totalPages := int(math.Ceil(float64(total) / float64(listPageSize)))
	var sb strings.Builder
	fmt.Fprintf(&sb, "Your memes (page %d/%d):\n\n", page+1, totalPages)
	for i, m := range memes {
		fmt.Fprintf(&sb, "%d. <b>%s</b> — %s — %s\n",
			page*listPageSize+i+1,
			html.EscapeString(m.Keywords),
			typeToDisplayName(m.MediaType),
			m.CreatedAt.Format("02.01.2006 15:04"))
	}
	return sb.String()
}

func listKeyboard(memes []entities.Meme, page int, total int64) *models.InlineKeyboardMarkup {
	totalPages := int(math.Ceil(float64(total) / float64(listPageSize)))
	pageStr := strconv.Itoa(page)

	// Split meme buttons into two rows of up to 5
	var row1, row2 []models.InlineKeyboardButton
	for i, m := range memes {
		num := page*listPageSize + i + 1
		btn := models.InlineKeyboardButton{
			Text:         strconv.Itoa(num),
			CallbackData: fmt.Sprintf("%s%d:%s", ListViewPrefix, m.ID, pageStr),
		}
		if i < 5 {
			row1 = append(row1, btn)
		} else {
			row2 = append(row2, btn)
		}
	}

	// Navigation row: Prev · Delete · Next
	var navRow []models.InlineKeyboardButton
	if page > 0 {
		navRow = append(navRow, models.InlineKeyboardButton{
			Text: "⬅️", CallbackData: ListPagePrefix + strconv.Itoa(page-1),
		})
	}
	navRow = append(navRow, models.InlineKeyboardButton{
		Text: "❌", CallbackData: ListDeletePrefix,
	})
	if page+1 < totalPages {
		navRow = append(navRow, models.InlineKeyboardButton{
			Text: "➡️", CallbackData: ListPagePrefix + strconv.Itoa(page+1),
		})
	}

	rows := [][]models.InlineKeyboardButton{row1}
	if len(row2) > 0 {
		rows = append(rows, row2)
	}
	rows = append(rows, navRow)

	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

func sendMeme(ctx context.Context, b *bot.Bot, chatID any, meme *entities.Meme, kb *models.InlineKeyboardMarkup) {
	caption := meme.Keywords
	switch meme.MediaType {
	case "photo":
		_, _ = b.SendPhoto(ctx, &bot.SendPhotoParams{
			ChatID:      chatID,
			Photo:       &models.InputFileString{Data: meme.FileID},
			Caption:     caption,
			ReplyMarkup: kb,
		})
	case "video":
		_, _ = b.SendVideo(ctx, &bot.SendVideoParams{
			ChatID:      chatID,
			Video:       &models.InputFileString{Data: meme.FileID},
			Caption:     caption,
			ReplyMarkup: kb,
		})
	case "animation":
		_, _ = b.SendAnimation(ctx, &bot.SendAnimationParams{
			ChatID:      chatID,
			Animation:   &models.InputFileString{Data: meme.FileID},
			Caption:     caption,
			ReplyMarkup: kb,
		})
	case "sticker":
		_, _ = b.SendSticker(ctx, &bot.SendStickerParams{
			ChatID:      chatID,
			Sticker:     &models.InputFileString{Data: meme.FileID},
			ReplyMarkup: kb,
		})
	case "voice":
		_, _ = b.SendVoice(ctx, &bot.SendVoiceParams{
			ChatID:      chatID,
			Voice:       &models.InputFileString{Data: meme.FileID},
			Caption:     caption,
			ReplyMarkup: kb,
		})
	case "audio":
		_, _ = b.SendAudio(ctx, &bot.SendAudioParams{
			ChatID:      chatID,
			Audio:       &models.InputFileString{Data: meme.FileID},
			Caption:     caption,
			ReplyMarkup: kb,
		})
	case "video_note":
		_, _ = b.SendVideoNote(ctx, &bot.SendVideoNoteParams{
			ChatID:      chatID,
			VideoNote:   &models.InputFileString{Data: meme.FileID},
			ReplyMarkup: kb,
		})
	default: // document
		_, _ = b.SendDocument(ctx, &bot.SendDocumentParams{
			ChatID:      chatID,
			Document:    &models.InputFileString{Data: meme.FileID},
			Caption:     caption,
			ReplyMarkup: kb,
		})
	}
}

// cbMessage extracts the accessible Message from a callback query.
func cbMessage(cb *models.CallbackQuery) *models.Message {
	if cb == nil {
		return nil
	}
	return cb.Message.Message
}

func typeToDisplayName(t string) string {
	switch t {
	case "photo":
		return "Photo"
	case "video":
		return "Video"
	case "animation":
		return "Animation"
	case "sticker":
		return "Sticker"
	case "voice":
		return "Voice"
	case "audio":
		return "Audio"
	case "video_note":
		return "Video Note"
	default:
		return "Document"
	}
}
