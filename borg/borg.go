package borg

import (
	"log"

	"github.com/stark-AI-ML/borg/telegram"
)

func Run() {

	log.Println("Starting Borg...")

	bot, err := telegram.NewBot()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Telegram logged in as:", bot.Self.UserName)

	telegram.Run(bot)
}


//  I do want to have this struct so that i can have multiple instances for agents and all

// package core

// type Borg struct {
// 	// state
// 	// services
// 	// agents
// }

// func New() (*Borg, error) {
// 	// initialize Borg
// }

// func (b *Borg) Run() {
// 	// start Borg
// }
