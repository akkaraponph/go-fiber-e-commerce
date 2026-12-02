package messages

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/IBM/sarama"
)

func TestParseBrokers(t *testing.T) {
	tests := []struct {
		in      string
		want    []string
		wantErr error
	}{
		{"", nil, ErrNoBrokers},
		{" , ", nil, ErrNoBrokers},
		{"localhost:19092", []string{"localhost:19092"}, nil},
		{" a:1 , b:2,", []string{"a:1", "b:2"}, nil},
	}
	for _, tt := range tests {
		got, err := ParseBrokers(tt.in)
		if !errors.Is(err, tt.wantErr) || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("ParseBrokers(%q) = %v, %v; want %v, %v", tt.in, got, err, tt.want, tt.wantErr)
		}
	}
}

func TestHeaderRoundTrip(t *testing.T) {
	in := map[string]string{"event-type": "order.created", "trace-id": "abc"}
	rh := toRecordHeaders(in)
	cm := &sarama.ConsumerMessage{Topic: "t", Key: []byte("k"), Value: []byte("v"), Partition: 2, Offset: 7}
	for i := range rh {
		cm.Headers = append(cm.Headers, &rh[i])
	}
	got := fromConsumerMessage(cm)
	if !reflect.DeepEqual(got.Headers, in) || string(got.Key) != "k" || string(got.Value) != "v" || got.Partition != 2 || got.Offset != 7 {
		t.Fatalf("unexpected message: %+v", got)
	}
	if toRecordHeaders(nil) != nil {
		t.Fatal("nil headers should map to nil")
	}
}

func TestPublishValidation(t *testing.T) {
	p := &Producer{}
	if _, _, err := p.Publish(context.Background(), Message{}); !errors.Is(err, ErrNoTopic) {
		t.Fatalf("want ErrNoTopic, got %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := p.Publish(ctx, Message{Topic: "t"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
}

func TestNewClientEmptyURL(t *testing.T) {
	if _, err := NewClient(""); !errors.Is(err, ErrNoBrokers) {
		t.Fatalf("want ErrNoBrokers, got %v", err)
	}
}

func TestNewClientUnreachable(t *testing.T) {
	_, err := NewClient("127.0.0.1:1")
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("want ErrUnavailable, got %v", err)
	}
}

// Integration tests run only when KAFKA_BROKER_URL points at a disposable broker.

func brokerURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("KAFKA_BROKER_URL")
	if url == "" {
		t.Skip("KAFKA_BROKER_URL not set; skipping broker integration test")
	}
	return url
}

func createTopic(t *testing.T, url string) string {
	t.Helper()
	brokers, _ := ParseBrokers(url)
	admin, err := sarama.NewClusterAdmin(brokers, NewConfig())
	if err != nil {
		t.Fatalf("cluster admin: %v", err)
	}
	defer admin.Close()
	topic := fmt.Sprintf("messages-test-%d", time.Now().UnixNano())
	if err := admin.CreateTopic(topic, &sarama.TopicDetail{NumPartitions: 1, ReplicationFactor: 1}, false); err != nil {
		t.Fatalf("create topic: %v", err)
	}
	t.Cleanup(func() {
		if a, err := sarama.NewClusterAdmin(brokers, NewConfig()); err == nil {
			_ = a.DeleteTopic(topic)
			_ = a.Close()
		}
	})
	return topic
}

func TestIntegrationPublishConsume(t *testing.T) {
	url := brokerURL(t)
	topic := createTopic(t, url)

	client, err := NewClient(url)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	producer, err := NewProducer(client)
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()

	want := Message{
		Topic:   topic,
		Key:     []byte("order-1"),
		Value:   []byte(`{"total":42}`),
		Headers: map[string]string{"event-type": "order.created", "trace-id": "t-1"},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, _, err := producer.Publish(ctx, want); err != nil {
		t.Fatal(err)
	}

	group, err := NewConsumerGroup(client, topic+"-group")
	if err != nil {
		t.Fatal(err)
	}
	var got Message
	err = group.Consume(ctx, []string{topic}, func(_ context.Context, m Message) error {
		got = m
		cancel()
		return nil
	})
	if err != nil {
		t.Fatalf("consume: %v", err)
	}
	if err := group.Close(); err != nil {
		t.Fatalf("close group: %v", err)
	}
	if got.Topic != topic || string(got.Key) != "order-1" || string(got.Value) != `{"total":42}` || !reflect.DeepEqual(got.Headers, want.Headers) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if got.Timestamp.IsZero() {
		t.Fatal("consumed message has no timestamp")
	}
}

func TestIntegrationHandlerErrorStopsAndRedelivers(t *testing.T) {
	url := brokerURL(t)
	topic := createTopic(t, url)

	client, err := NewClient(url)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	producer, err := NewProducer(client)
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if _, _, err := producer.Publish(ctx, Message{Topic: topic, Key: []byte("k"), Value: []byte("poison")}); err != nil {
		t.Fatal(err)
	}

	groupID := topic + "-group"
	boom := errors.New("boom")
	group, err := NewConsumerGroup(client, groupID)
	if err != nil {
		t.Fatal(err)
	}
	err = group.Consume(ctx, []string{topic}, func(context.Context, Message) error { return boom })
	if !errors.Is(err, boom) {
		t.Fatalf("want handler error, got %v", err)
	}
	if err := group.Close(); err != nil {
		t.Fatalf("close group: %v", err)
	}

	// The failed message was not committed, so the same group sees it again.
	group, err = NewConsumerGroup(client, groupID)
	if err != nil {
		t.Fatal(err)
	}
	defer group.Close()
	var redelivered Message
	cctx, ccancel := context.WithCancel(ctx)
	defer ccancel()
	if err := group.Consume(cctx, []string{topic}, func(_ context.Context, m Message) error {
		redelivered = m
		ccancel()
		return nil
	}); err != nil {
		t.Fatalf("consume: %v", err)
	}
	if string(redelivered.Value) != "poison" || redelivered.Offset != 0 {
		t.Fatalf("want redelivery of offset 0, got %+v", redelivered)
	}
}
