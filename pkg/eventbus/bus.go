package eventbus

import "context"

const AllEvents = "*"

type Publisher interface {
	Publish(context.Context, Event) error
}
type StrictPublisher interface {
	Publisher
	PublishStrict(context.Context, Event) error
}
type Subscriber interface {
	Subscribe(string, EventHandler) (string, error)
	Unsubscribe(string, string) error
}
type Bus interface {
	Publisher
	Subscriber
	Close() error
}
type Middleware func(EventHandler) EventHandler
