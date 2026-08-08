package orchestrator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func checkSpeakHealth(w http.ResponseWriter, r *http.Request) {

	resp, err := http.Get("http://localhost:7000/health")

	if err != nil {
		http.Error(
			w,
			"Failed to call API",
			http.StatusInternalServerError,
		)
		return
	}

	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")

	io.Copy(w, resp.Body)
}

func speak(w http.ResponseWriter, r *http.Request) {

	payload := map[string]interface{}{
		"text":  "Hello world",
		"voice": "default",
	}

	jsonData, err := json.Marshal(payload)

	if err != nil {
		http.Error(
			w,
			"Failed to encode JSON",
			http.StatusInternalServerError,
		)
		return
	}

	resp, err := http.Post(
		"http://localhost:7000/speak",
		"application/json",
		bytes.NewBuffer(jsonData),
	)

	if err != nil {
		http.Error(
			w,
			"Failed to call API",
			http.StatusInternalServerError,
		)
		return
	}

	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)

	io.Copy(w, resp.Body)
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, Go!")
}
