package kafka

import (
	"github.com/confluentinc/confluent-kafka-go/kafka"
)

// Producer wraps a Confluent Kafka producer instance
type Producer struct {
	p *kafka.Producer
}

// NewProducer creates and configures a new Kafka producer.
// - brokers: comma-separated list of Kafka broker addresses, e.g. "localhost:9092"
func NewProducer(brokers string) (*Producer, error) {
	// Kafka producer configuration
	p, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers":  brokers, // Kafka broker(s) to connect to
		"security.protocol": "PLAINTEXT", 
		"acks":               "all",   // Wait for all replicas to acknowledge
		"enable.idempotence": true,    // Ensure exactly-once delivery
	})
	if err != nil {
		return nil, err
	}

	// Start a goroutine to handle delivery reports (success/failure of sent messages)
	go func() {
		for e := range p.Events() {
			switch ev := e.(type) {
			case *kafka.Message:
				if ev.TopicPartition.Error != nil {
					// If the message fails to deliver, log it
					println("❌ Kafka delivery failed:", ev.TopicPartition.Error.Error())
				} else {
					// Optional: you can log successful deliveries here
					 println("✅ Delivered to", ev.TopicPartition.String())
				}
			}
		}
	}()

	return &Producer{p: p}, nil
}

// Publish sends a message to a given topic with a key and value.
// - topic: Kafka topic name
// - key:   used for partitioning (same key → same partition)
// - value: the message payload (JSON or Avro or Protobuf)
// Publish implements domain.EventPublisher
func (pr *Producer) Publish(topic string, key string, value []byte) error {
	return pr.p.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{Topic: &topic, Partition: kafka.PartitionAny},
		Key:            []byte(key),
		Value:          value,
	}, nil)
}

// Close flushes any pending messages and closes the producer
func (pr *Producer) Close() {
	pr.p.Flush(5000) // wait up to 5 seconds to deliver pending messages
	pr.p.Close()
}
