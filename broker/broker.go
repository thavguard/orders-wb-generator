package broker

import (
	"context"
	"fmt"
	"os"

	"github.com/segmentio/kafka-go"
)

type BrokerSerive struct {
	Writer *kafka.Writer
}

func CreateProvider() *BrokerSerive {
	fmt.Println(os.Getenv("KAFKA_HOST"))
	w := &kafka.Writer{
		Addr:  kafka.TCP(os.Getenv("KAFKA_HOST")),
		Topic: "orders",
	}

	return &BrokerSerive{Writer: w}
}

func (broker *BrokerSerive) Close() {
	broker.Writer.Close()
}

func (broker *BrokerSerive) WriteMessages(ctx context.Context, messages []kafka.Message) {
	err := broker.Writer.WriteMessages(ctx, messages...)

	if err != nil {
		fmt.Printf("failed to write messages: %v\n", err)
	}

	if err := broker.Writer.Close(); err != nil {
		fmt.Printf("failed to close writer: %v\n", err)
	}
}
