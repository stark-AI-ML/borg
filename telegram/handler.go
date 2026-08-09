package telegram

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Run(bot *tgbotapi.BotAPI) {

	// Register commands

	commands := []tgbotapi.BotCommand{
		{
			Command:     "start",
			Description: "Start the bot",
		},
		{
			Command:     "update_task",
			Description: "update your daily task",
		},
		{
			Command:     "get_task",
			Description: "get your daily task",
		},
		{
			Command:     "help",
			Description: "Show help",
		},
	}

	_, err := bot.Request(
		tgbotapi.NewSetMyCommands(commands...),
	)

	if err != nil {
		fmt.Println("Error setting commands:", err)
	}

	// Continuously look for new messages

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {

		if update.Message == nil {
			continue
		}

		fmt.Println("Received:", update.Message.Text)

		switch update.Message.Text {

		case "/start":

			keyboard := Start()

			msg := tgbotapi.NewMessage(
				update.Message.Chat.ID,
				"Choose Task",
			)

			msg.ReplyMarkup = keyboard

			_, err := bot.Send(msg)

			if err != nil {
				fmt.Println("Error sending message:", err)
			}

		case "/help":

			msg := tgbotapi.NewMessage(
				update.Message.Chat.ID,
				"Help message here",
			)

			bot.Send(msg)

		case "/update_task":

			msg := tgbotapi.NewMessage(
				update.Message.Chat.ID,
				"Please enter your task",
			)
			bot.Send(msg)

		// case "/get_task":

		// 	task := Get_task()
		// }

		case "upload_video":
			if update.CallbackQuery != nil {

				callback := update.CallbackQuery

				// Acknowledge button click
				bot.Request(tgbotapi.NewCallback(
					callback.ID,
					"",
				))

				switch callback.Data {

				case "shlok_ids":

					msg := tgbotapi.NewMessage(
						callback.Message.Chat.ID,
						"Choose what you want to do:",
					)

					msg.ReplyMarkup = Upload_video()

					bot.Send(msg)
				}
			}
		}
	}
}
