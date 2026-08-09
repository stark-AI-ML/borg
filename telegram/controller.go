package telegram

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Start() tgbotapi.ReplyKeyboardMarkup {

	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("upload_video"),
			tgbotapi.NewKeyboardButton("mark_it_as_done"),
			tgbotapi.NewKeyboardButton("show_daily_task"),
			tgbotapi.NewKeyboardButton("get_tech_news"),
		),
	)
	return keyboard
}

func Get_task() {

	// msg := tgbotapi.Message()

}

// func uploadVideo() tgbotapi.ReplyKeyboardMarkup {

// 	keyboard := tgbotapi.NewKeyboardButton("write text layout : "),

// }

// func pload_video() tgbotapi.InlineKeyboardMarkup {
// 	return tgbotapi.NewInlineKeyboardMarkup(
// 		tgbotapi.NewInlineKeyboardRow(
// 			tgbotapi.NewInlineKeyboardButtonData("edit", "write Text"),
// 			tgbotapi.NewInlineKeyboardButtonData("edit", "colour graident"),
// 		),
// 		tgbotapi.NewInlineKeyboardRow(
// 			tgbotapi.NewInlineKeyboardButtonData("instagram", "video"),
// 		),
// 	)
// }

func Upload_video() tgbotapi.InlineKeyboardMarkup {

	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				"Rudresh Id's",
				"Shlok Id's",
			),
		),
	)
}
