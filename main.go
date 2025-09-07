package main

import (
	"fmt"
	"github.com/DukeXCode/lm-studio-go"
	"log"
	"os"
)

func loadSystemPrompt(filepath string) (string, error) {
	content, err := os.ReadFile(filepath)
	if err != nil {
		return "", fmt.Errorf("failed to read system prompt file: %w", err)
	}
	return string(content), nil
}

func main() {
	fmt.Println("Started...")

	url := "http://localhost:1234/v1/chat/completions"
	model := "google/gemma-3-12b"
	systemPrompt, err := loadSystemPrompt("system_prompt.md")
	if err != nil {
		log.Fatalf("Error loading system prompt: %v", err)
	}
	userContent := os.Args[1:][0]
	messages := []lm.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userContent},
	}
	temperature := 0.7

	response, err := lm.SendChatCompletion(url, model, messages, temperature)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if len(response.Choices) > 0 {
		fmt.Println("Assistant:", response.Choices[0].Message.Content)
	} else {
		fmt.Println("No choices in response.")
	}
}
