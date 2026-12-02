// Package messages provides a small Kafka-protocol messaging layer built on
// IBM/sarama. The same code works against Apache Kafka and Redpanda; the broker
// is selected only by the KAFKA_BROKER_URL value passed to NewClient.
package messages

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/IBM/sarama"
)

const clientID = "go-fiber-commerce"

var (
	// ErrNoBrokers is returned when the broker URL contains no addresses.
	ErrNoBrokers = errors.New("messages: KAFKA_BROKER_URL is empty")
	// ErrUnavailable is returned when no broker can be reached at initialization.
	ErrUnavailable = errors.New("messages: broker unavailable")
	// ErrNoTopic is returned when publishing a message without a topic.
	ErrNoTopic = errors.New("messages: topic is required")
)

// Message is a broker-neutral record. Partition, Offset and Timestamp are set
// on consumed messages only.
type Message struct {
	Topic     string
	Key       []byte
	Value     []byte
	Headers   map[string]string
	Partition int32
	Offset    int64
	Timestamp time.Time
}

// ParseBrokers splits a comma-separated host:port list.
func ParseBrokers(url string) ([]string, error) {
	var brokers []string
	for _, b := range strings.Split(url, ",") {
		if b = strings.TrimSpace(b); b != "" {
			brokers = append(brokers, b)
		}
	}
	if len(brokers) == 0 {
		return nil, ErrNoBrokers
	}
	return brokers, nil
}

// NewConfig returns the shared sarama configuration used by the client,
// producer and consumer group. Plaintext only: intended for local development.
func NewConfig() *sarama.Config {
	cfg := sarama.NewConfig()
	cfg.ClientID = clientID
	cfg.Net.DialTimeout = 5 * time.Second
	cfg.Net.ReadTimeout = 10 * time.Second
	cfg.Net.WriteTimeout = 5 * time.Second
	cfg.Metadata.Retry.Max = 3
	cfg.Metadata.Retry.Backoff = 250 * time.Millisecond

	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Producer.Retry.Max = 3
	cfg.Producer.Return.Successes = true
	cfg.Producer.Return.Errors = true

	cfg.Consumer.Return.Errors = true
	cfg.Consumer.Offsets.Initial = sarama.OffsetOldest
	cfg.Consumer.Offsets.AutoCommit.Enable = true
	return cfg
}

// NewClient connects to the brokers in brokerURL and verifies connectivity by
// refreshing cluster metadata. The caller owns the client and closes it last.
func NewClient(brokerURL string) (sarama.Client, error) {
	brokers, err := ParseBrokers(brokerURL)
	if err != nil {
		return nil, err
	}
	client, err := sarama.NewClient(brokers, NewConfig())
	if err != nil {
		return nil, fmt.Errorf("%w: %v: %w", ErrUnavailable, brokers, err)
	}
	if err := client.RefreshMetadata(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("%w: %v: %w", ErrUnavailable, brokers, err)
	}
	if len(client.Brokers()) == 0 {
		_ = client.Close()
		return nil, fmt.Errorf("%w: %v: no brokers in metadata", ErrUnavailable, brokers)
	}
	return client, nil
}

// Producer publishes messages synchronously.
type Producer struct {
	p sarama.SyncProducer
}

// NewProducer creates a producer on a shared client. Closing the producer does
// not close the client.
func NewProducer(client sarama.Client) (*Producer, error) {
	p, err := sarama.NewSyncProducerFromClient(client)
	if err != nil {
		return nil, fmt.Errorf("messages: create producer: %w", err)
	}
	return &Producer{p: p}, nil
}

// Publish sends msg and waits for the broker acknowledgement.
func (p *Producer) Publish(ctx context.Context, msg Message) (int32, int64, error) {
	if msg.Topic == "" {
		return 0, 0, ErrNoTopic
	}
	if err := ctx.Err(); err != nil {
		return 0, 0, err
	}
	pm := &sarama.ProducerMessage{Topic: msg.Topic, Headers: toRecordHeaders(msg.Headers)}
	if msg.Key != nil {
		pm.Key = sarama.ByteEncoder(msg.Key)
	}
	if msg.Value != nil {
		pm.Value = sarama.ByteEncoder(msg.Value)
	}
	partition, offset, err := p.p.SendMessage(pm)
	if err != nil {
		return 0, 0, fmt.Errorf("messages: publish to %q: %w", msg.Topic, err)
	}
	return partition, offset, nil
}

// Close flushes pending messages and releases the producer.
func (p *Producer) Close() error { return p.p.Close() }

// Handler processes one consumed message. Returning an error stops consumption
// without committing that message, so it is redelivered on the next run.
type Handler func(ctx context.Context, msg Message) error

// ConsumerGroup consumes topics as a member of a consumer group.
type ConsumerGroup struct {
	g sarama.ConsumerGroup
}

// NewConsumerGroup joins groupID on a shared client. Closing the group does not
// close the client.
func NewConsumerGroup(client sarama.Client, groupID string) (*ConsumerGroup, error) {
	if groupID == "" {
		return nil, errors.New("messages: group id is required")
	}
	g, err := sarama.NewConsumerGroupFromClient(groupID, client)
	if err != nil {
		return nil, fmt.Errorf("messages: create consumer group %q: %w", groupID, err)
	}
	return &ConsumerGroup{g: g}, nil
}

// Consume blocks until ctx is cancelled (returns nil), the group is closed
// (returns nil), or h returns an error (returns that error).
func (c *ConsumerGroup) Consume(ctx context.Context, topics []string, h Handler) error {
	if len(topics) == 0 {
		return errors.New("messages: at least one topic is required")
	}
	if ctx.Err() != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		for {
			select {
			case err, ok := <-c.g.Errors():
				if !ok {
					return
				}
				log.Printf("messages: consumer group error: %v", err)
			case <-ctx.Done():
				return
			}
		}
	}()

	gh := &groupHandler{handle: h, cancel: cancel}
	for {
		err := c.g.Consume(ctx, topics, gh)
		if herr := gh.failure(); herr != nil {
			return herr
		}
		switch {
		case errors.Is(err, sarama.ErrClosedConsumerGroup):
			return nil
		case ctx.Err() != nil && errors.Is(err, ctx.Err()):
			return nil
		case err != nil:
			return fmt.Errorf("messages: consume %v: %w", topics, err)
		}
		if ctx.Err() != nil {
			return nil
		}
	}
}

// Close leaves the group. Marked offsets are committed during session release.
func (c *ConsumerGroup) Close() error { return c.g.Close() }

type groupHandler struct {
	handle Handler
	cancel context.CancelFunc

	mu  sync.Mutex
	err error
}

func (*groupHandler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (*groupHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (g *groupHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for {
		select {
		case m, ok := <-claim.Messages():
			if !ok {
				return nil
			}
			if sess.Context().Err() != nil {
				return nil
			}
			msg := fromConsumerMessage(m)
			if err := g.handle(sess.Context(), msg); err != nil {
				if sessionErr := sess.Context().Err(); sessionErr != nil && errors.Is(err, sessionErr) {
					return nil
				}
				g.fail(fmt.Errorf("messages: handle %s/%d@%d: %w", m.Topic, m.Partition, m.Offset, err))
				return nil
			}
			sess.MarkMessage(m, "")
		case <-sess.Context().Done():
			return nil
		}
	}
}

// fail records the first handler error and stops the session.
func (g *groupHandler) fail(err error) {
	g.mu.Lock()
	if g.err == nil {
		g.err = err
	}
	g.mu.Unlock()
	g.cancel()
}

func (g *groupHandler) failure() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.err
}

func toRecordHeaders(h map[string]string) []sarama.RecordHeader {
	if len(h) == 0 {
		return nil
	}
	out := make([]sarama.RecordHeader, 0, len(h))
	for k, v := range h {
		out = append(out, sarama.RecordHeader{Key: []byte(k), Value: []byte(v)})
	}
	return out
}

func fromConsumerMessage(m *sarama.ConsumerMessage) Message {
	var headers map[string]string
	if len(m.Headers) > 0 {
		headers = make(map[string]string, len(m.Headers))
		for _, h := range m.Headers {
			if h != nil {
				headers[string(h.Key)] = string(h.Value)
			}
		}
	}
	return Message{
		Topic:     m.Topic,
		Key:       m.Key,
		Value:     m.Value,
		Headers:   headers,
		Partition: m.Partition,
		Offset:    m.Offset,
		Timestamp: m.Timestamp,
	}
}
