package christmas

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"

	"github.com/GoogleCloudPlatform/functions-framework-go/functions"
)

type DiscordMessage struct {
	Content string `json:"content"`
}

func SendChristmasQuote(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Max-Age", "3600")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")

	quote := ChristmasQuotes[rand.Intn(len(ChristmasQuotes))]

	discordURL := os.Getenv("DISCORD_URL")
	if discordURL == "" {
		http.Error(w, "DISCORD_URL environment variable not set", http.StatusInternalServerError)
		return
	}

	message := DiscordMessage{
		Content: quote,
	}

	payload, err := json.Marshal(message)
	if err != nil {
		http.Error(w, "Failed to marshal JSON", http.StatusInternalServerError)
		return
	}

	resp, err := http.Post(discordURL, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to send request to Discord: %v", err), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		http.Error(w, fmt.Sprintf("Discord returned status code: %d", resp.StatusCode), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("Quote sent: %s", quote)))
}

func init() {
	functions.HTTP("christmas-quote-function", SendChristmasQuote)
}
