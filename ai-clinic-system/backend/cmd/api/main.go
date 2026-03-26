package main

import (
	"log"
	"os"

	"ai-clinic-system/internal/api"
	"ai-clinic-system/internal/db"
	"ai-clinic-system/internal/llm"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/clinic?sslmode=disable"
	}

	database, err := db.Connect(dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Println("WARNING: OPENAI_API_KEY is not set. AI operations will fail.")
	}
	llmClient := llm.NewLLMClient(apiKey)

	server := api.NewServer(database, llmClient)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := server.Start(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
