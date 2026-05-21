package dict

import (
	"fmt"

	"github.com/madeinheaven91/sohra_bot/common/config"
)

const (
	LangEN = "en"
	LangRU = "ru"
)

const (
	Start       = "start"
	Help        = "help"
	AskTitle    = "ask_title"
	SaveSuccess = "save_success"
	Save        = "save"
	ListHeader  = "your_memes_list"

	KbHelp = "kb_help"
	KbMyMemes = "kb_my_memes"

	ErrMemesNotFound = "err_notfound"
	ErrNoMemesYet    = "err_nomemesyet"
	ErrMemeExists    = "err_exists"
	ErrSaveFail      = "err_savefail"
	ErrDeleteFail    = "err_deletefail"
	ErrEditFail      = "err_editfail"
	ErrInvalid       = "err_invalid"

	AskNewTitle = "ask_new_title"
	EditSuccess = "edit_success"
)

var dict = map[string]map[string]string{
	LangEN: langEN,
	LangRU: langRU,
}

var langEN = map[string]string{
	AskTitle:    "What should this meme be titled?",
	SaveSuccess: "Meme saved as <b>\"%s\"</b>!",
	Save:        "Meme saved!",
	ListHeader:  "Your memes (%d/%d):\n\n",

	KbHelp: "Help",
	KbMyMemes: "My memes",

	ErrMemesNotFound: "No memes found.",
	ErrNoMemesYet:    "You haven't saved any memes yet.",
	ErrMemeExists:    "This meme already exists with title: %s",
	ErrSaveFail:      "Failed to save the meme. Please try again.",
	ErrDeleteFail:    "Failed to delete meme. Please try again.",
	ErrEditFail:      "Failed to update meme. Please try again.",
	ErrInvalid:       "Invalid meme.",

	AskNewTitle: "Send the new title for this meme:",
	EditSuccess: "Title updated!",
}
var langRU = map[string]string{
	AskTitle:    "Как называется этот мем?",
	SaveSuccess: "Мем сохранен как <b>\"%s\"</b>!",
	Save:        "Мем сохранен!",
	ListHeader:  "Ваши мемы (%d/%d):\n\n",

	KbHelp: "Помощь",
	KbMyMemes: "Мои мемы",

	ErrMemesNotFound: "Мемы не найдены.",
	ErrNoMemesYet:    "Вы пока не сохранили ни одного мема.",
	ErrMemeExists:    "Мем уже сохранен с названием: %s",
	ErrSaveFail:      "Не удалось сохранить мем. Попробуйте снова.",
	ErrDeleteFail:    "Не удалось удалисть мем. Попробуйте снова.",
	ErrEditFail:      "Не удалось обновить мем. Попробуйте снова.",
	ErrInvalid:       "Неверный мем.",

	AskNewTitle: "Отправь новое название для этого мема:",
	EditSuccess: "Название обновлено!",
}

func Init(c config.Config) {
	u := c.Bot.BotUsername

	dict[LangEN][Start] = fmt.Sprintf(`
Welcome! 👋

Just send me a picture, video or audio and I will save it for you to use later!

To search for a saved meme, start typing @%s and a search query, then select your desired meme from the list.

You can also add me to a group for you to add new memes easier! Just give me an access to messages, reply to a funny picture, enter meme's description and mention me.
`, u)
	dict[LangEN][Help] = fmt.Sprintf(`
Just send me a picture, video or audio and I will save it for you to use later!

To search for a saved meme, start typing @%s and a search query, then select your desired meme from the list.

You can also add me to a group for you to add new memes easier! Just give me an access to messages, reply to a funny picture, enter meme's description and mention me.
`, u)
	dict[LangRU][Start] = fmt.Sprintf(`
Привет! 👋

Пришли мне фото, видео, аудио, голосовое или кружок, и я сохраню его для тебя!

Чтобы найти сохраненку, начни писать в чате @%s и поисковый запрос, а затем выбери из выпадающего списка.

Меня также можно добаить в группу, чтобы сохранять мемы было легче! Добавь меня в группу, дай доступ к сообщениям, ответь на смешную картинку и введи название с упоминанием меня.
`, u)
	dict[LangRU][Help] = fmt.Sprintf(`
Пришли мне фото, видео, аудио, голосовое или кружок, и я сохраню его для тебя!

Чтобы найти сохраненку, начни писать в чате @%s и поисковый запрос, а затем выбери из выпадающего списка.

Меня также можно добаить в группу, чтобы сохранять мемы было легче! Добавь меня в группу, дай доступ к сообщениям, ответь на смешную картинку и введи название с упоминанием меня.
`, u)

	fmt.Println(dict)

}

// G returns the message for the given lang and msg code.
// Falls back to English if the lang is not found.
func G(lang, msg string) string {
	if m, ok := dict[lang]; ok {
		if s, ok := m[msg]; ok {
			return s
		}
		return "unknown message"
	}
	return dict[LangEN][msg]
}
