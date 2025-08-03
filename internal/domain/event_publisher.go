package domain

type EventPublisher interface {
    Publish(topic string, key string, value []byte) error
}
