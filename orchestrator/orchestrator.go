package orchestrator

import (
	"fmt"
	"net/http"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func Run(bot *tgbotapi.BotAPI) {

	http.HandleFunc("/", hello)
	http.HandleFunc("/checkSpeak", checkSpeakHealth)
	http.HandleFunc("/speak", speak)

	go startHTTPServer()

	// This blocks and continuously handles Telegram updates.
	// telegramRun(bot)
}

func startHTTPServer() {

	fmt.Println("HTTP server listening on :8080")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("HTTP server error:", err)
	}
}
