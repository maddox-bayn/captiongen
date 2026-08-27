package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
)

// ---- Types for talking to the AI API ----

type chatRequest struct {
	Model       string    `json:"model"`
	Messages    []message `json:"messages"`
	Temperature float64   `json:"temperature"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message message `json:"message"`
	} `json:"choices"`
}

// ---- Page data for the template ----

type pageData struct {
	Topic  string
	Tone   string
	Result string
	Error  string
}

var tmpl = template.Must(template.ParseGlob("templates/*.html"))

func indexHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		render(w, pageData{})

	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			render(w, pageData{Error: "Could not read your submission."})
			return
		}

		topic := r.FormValue("topic")
		tone := r.FormValue("tone")

		if topic == "" {
			render(w, pageData{Tone: tone, Error: "Please enter a topic."})
			return
		}

		result, err := generateCaptions(topic, tone)
		if err != nil {
			log.Println("generation error:", err)
			render(w, pageData{Topic: topic, Tone: tone, Error: "Something went wrong generating captions. Please try again."})
			return
		}

		render(w, pageData{Topic: topic, Tone: tone, Result: result})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func render(w http.ResponseWriter, data pageData) {
	if err := tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// generateCaptions calls Groq's OpenAI-compatible chat completions endpoint
// using only net/http and encoding/json from the standard library.
func generateCaptions(topic, tone string) (string, error) {
	apiKey := os.Getenv("GROQ_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("GROQ_API_KEY environment variable is not set")
	}

	prompt := fmt.Sprintf(
		"Write 3 short, catchy social media captions about %q. Number them 1-3. No extra commentary, just the captions.",
		topic,
	)
	if tone != "" {
		prompt = fmt.Sprintf(
			"Write 3 short, catchy social media captions about %q in a %s tone. Number them 1-3. No extra commentary, just the captions.",
			topic, tone,
		)
	}

	model := os.Getenv("GROQ_MODEL")
	if model == "" {
		model = "openai/gpt-oss-120b" // override with GROQ_MODEL if this gets deprecated
	}

	reqBody := chatRequest{
		Model: model,
		Messages: []message{
			{Role: "user", Content: prompt},
		},
		Temperature: 0.8,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest(http.MethodPost, "https://api.groq.com/openai/v1/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("groq api returned status %d: %s", resp.StatusCode, string(respBytes))
	}

	var parsed chatResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", err
	}

	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("no choices returned from api")
	}

	return parsed.Choices[0].Message.Content, nil
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.Handle("/static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("static")),
	))
	http.HandleFunc("/", indexHandler)

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
