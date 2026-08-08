// package main

// import (
// 	// "os"
// 	// "os/exec"
// 	// "path/filepath"
// 	"bytes"
// 	"encoding/json"
// 	"fmt"
// 	"io"
// 	"log"
// 	"net/http"

// 	"github.com/gordonklaus/portaudio"
// 	"github.com/joho/godotenv"
// 	"github.com/stark-AI-ML/borg/telegram"
// )

func listen() {
	portaudio.Initialize()
	defer portaudio.Terminate()

	buffer := make([]int16, 512)

	stream, err := portaudio.OpenDefaultStream(
		1,     // input channels
		0,     // output channels
		16000, // sample rate
		len(buffer),
		&buffer,
	)

	if err != nil {
		panic(err)
	}

	stream.Start()
	defer stream.Close()

	for {
		stream.Read()

		fmt.Println("audio samples:", len(buffer))
	}
}

func checkSpeakHealth(w http.ResponseWriter, r *http.Request) {
	// Make a request to another server
	resp, err := http.Get("http://localhost:7000/health")
	if err != nil {
		http.Error(w, "Failed to call API", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Copy the response back to the client
	w.Header().Set("Content-Type", "application/json")
	io.Copy(w, resp.Body)
}

func speak(w http.ResponseWriter, r *http.Request) {

	payload := map[string]interface{}{
		"text":  "Hello world",
		"voice": "default",
	}

	// Convert payload to JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
		return
	}

	// Send POST request
	resp, err := http.Post(
		"http://localhost:7000/speak",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		http.Error(w, "Failed to call API", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Forward response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)

	io.Copy(w, resp.Body)
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, Go!")
}

func main() {
	http.HandleFunc("/", hello)
	http.HandleFunc("/checkSpeak", checkSpeakHealth)
	http.HandleFunc("/speak", speak)

	fmt.Println("Listening on :8080")
	http.ListenAndServe(":8080", nil)

	// Load .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env")
	}

	// Create bot
	bot, err := telegram.NewBot()

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Logged in as:", bot.Self.UserName)

	// Start Telegram update loop
	telegram.Run(bot)
}
