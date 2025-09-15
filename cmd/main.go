package main

import (
	"context"
	"log"
	"orders-generator/broker"
	usecases "orders-generator/use-cases"

	"github.com/joho/godotenv"
)

func init() {
	// loads values from .env into the system
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found")
	}
}

func main() {
	ctx := context.Background()

	// Init provider
	brokerService := *broker.CreateProvider()

	// Write messages
	usecases.WriteMessages(ctx, &brokerService)

}
