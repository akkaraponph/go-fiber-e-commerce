# messages

Small Kafka-protocol messaging layer on [`IBM/sarama`](https://github.com/IBM/sarama). The
same code runs against Redpanda and Apache Kafka; the broker is chosen only by
`KAFKA_BROKER_URL`.

> Local development only: connections are plaintext (no TLS/SASL) and the Compose stack is
> single-node. Add TLS/SASL before any shared deployment.

## Run the brokers

```bash
docker compose -f internal/platform/messages/docker-compose.yaml up -d --wait
```

| Broker | `KAFKA_BROKER_URL` | In-network address |
| --- | --- | --- |
| Redpanda (`v25.2.10`) | `localhost:19092` | `redpanda:9092` |
| Apache Kafka (`4.1.1`, KRaft, no ZooKeeper) | `localhost:29092` | `kafka:9092` |

Each service has a health check, so `--wait` returns when both are healthy. Stop and remove
data with `docker compose -f internal/platform/messages/docker-compose.yaml down -v`.

## Switch brokers

Set the shell variable or edit `.env`; `env-sample` is a template for `.env`. The environment
takes precedence over `.env`. A comma-separated list is accepted.

```bash
KAFKA_BROKER_URL=localhost:19092 go run ./internal/platform/messages/example   # Redpanda
KAFKA_BROKER_URL=localhost:29092 go run ./internal/platform/messages/example   # Kafka
```

## Use

```go
client, err := messages.NewClient(configs.KAFKA_BROKER_URL) // dials and checks metadata
if err != nil { return err }                                // errors.Is(err, messages.ErrUnavailable)
defer client.Close()                                        // closed last

producer, err := messages.NewProducer(client)
if err != nil { return err }
defer producer.Close()
partition, offset, err := producer.Publish(ctx, messages.Message{
    Topic:   "orders",
    Key:     []byte("order-1"),
    Value:   []byte(`{"status":"created"}`),
    Headers: map[string]string{"event-type": "order.created"},
})
if err != nil { return err }

group, err := messages.NewConsumerGroup(client, "billing")
if err != nil { return err }
defer group.Close()
err = group.Consume(ctx, []string{"orders"}, func(ctx context.Context, m messages.Message) error {
    return nil // return an error to stop without committing this message
})
```

Behavior to know:

- `Consume` returns `nil` when `ctx` is cancelled or the group is closed.
- A handler error stops consumption, is returned wrapped with topic/partition/offset, and the
  message is **not** committed, so it is redelivered on the next run. Retry and dead-letter
  policy belong to the caller.
- Delivery is at-least-once; handlers should be idempotent.
- Producer and consumer group never close the shared client. Shut down in this order: cancel
  the context, `group.Close()`, `producer.Close()`, `client.Close()`.
- Duplicate header keys on a consumed message collapse to the last value.
- Topics auto-create on both local brokers.

## Test

Unit tests always run. Integration tests run only when `KAFKA_BROKER_URL` is set and create
and delete their own uniquely named topics, so point them at a disposable broker.

```bash
go test -race -count=1 ./internal/platform/messages/...
KAFKA_BROKER_URL=localhost:19092 go test -race -count=1 -v ./internal/platform/messages/
KAFKA_BROKER_URL=localhost:29092 go test -race -count=1 -v ./internal/platform/messages/
```
