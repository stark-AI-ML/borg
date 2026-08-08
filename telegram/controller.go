package telegram

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Start() tgbotapi.ReplyKeyboardMarkup {

	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("upload video"),
			tgbotapi.NewKeyboardButton("mark it as done"),
			tgbotapi.NewKeyboardButton("show your daily task"),
			tgbotapi.NewKeyboardButton("get tech news"),
		),
	)
	return keyboard
}

func Get_task() {

	// msg := tgbotapi.Message
}
