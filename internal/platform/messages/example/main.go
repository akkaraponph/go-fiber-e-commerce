// Command example publishes one message and consumes it back.
//
//	KAFKA_BROKER_URL=localhost:19092 go run ./internal/platform/messages/example
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/refactorroom/go-fiber-e-commerce/internal/platform/messages"
	"github.com/refactorroom/go-fiber-e-commerce/pkg/configs"
)

const topic = "commerce.example"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client, err := messages.NewClient(configs.KAFKA_BROKER_URL)
	if err != nil {
		return err
	}
	defer client.Close() // closed last, after producer and group

	producer, err := messages.NewProducer(client)
	if err != nil {
		return err
	}
	defer producer.Close()

	id := fmt.Sprintf("order-%d", time.Now().UnixNano())
	partition, offset, err := producer.Publish(ctx, messages.Message{
		Topic:   topic,
		Key:     []byte(id),
		Value:   []byte(`{"status":"created"}`),
		Headers: map[string]string{"event-type": "order.created"},
	})
	if err != nil {
		return err
	}
	log.Printf("published key=%s partition=%d offset=%d", id, partition, offset)

	group, err := messages.NewConsumerGroup(client, "commerce-example")
	if err != nil {
		return err
	}
	defer group.Close()

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	err = group.Consume(ctx, []string{topic}, func(_ context.Context, m messages.Message) error {
		log.Printf("consumed key=%s headers=%v value=%s offset=%d", m.Key, m.Headers, m.Value, m.Offset)
		if string(m.Key) == id {
			cancel() // stop after our own message; it is marked and committed on Close
		}
		return nil
	})
	if err != nil {
		return err
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return errors.New("timed out waiting for the published message")
	}
	return nil
}
