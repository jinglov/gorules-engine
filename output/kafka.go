package output

import (
	"encoding/json"
	"fmt"

	"github.com/Shopify/sarama"
)

// kafkaProducer is the subset needed from sarama.SyncProducer.
type kafkaProducer interface {
	SendMessage(*sarama.ProducerMessage) (partition int32, offset int64, err error)
	Close() error
}

// KafkaOutput sends each result as JSON to one Kafka topic. The caller owns
// the output and must close it after all engine workers have stopped.
type KafkaOutput struct {
	topic    string
	producer kafkaProducer
}

var _ Output = (*KafkaOutput)(nil)

// NewKafkaOutput creates a synchronous Kafka producer. Sarama handles retries
// according to config. If config is nil, Sarama defaults are used with
// acknowledgements from all in-sync replicas. The supplied config is copied.
func NewKafkaOutput(brokers []string, topic string, config *sarama.Config) (*KafkaOutput, error) {
	if len(brokers) == 0 || topic == "" {
		return nil, fmt.Errorf("kafka brokers and topic are required")
	}
	var cfg sarama.Config
	if config == nil {
		cfg = *sarama.NewConfig()
		cfg.Producer.RequiredAcks = sarama.WaitForAll
	} else {
		cfg = *config
	}
	// SyncProducer requires both successes and errors to be reported internally.
	cfg.Producer.Return.Successes = true
	cfg.Producer.Return.Errors = true
	producer, err := sarama.NewSyncProducer(brokers, &cfg)
	if err != nil {
		return nil, fmt.Errorf("create kafka producer: %w", err)
	}
	return &KafkaOutput{topic: topic, producer: producer}, nil
}

// Send blocks until Kafka acknowledges the message or Sarama's retries fail.
func (k *KafkaOutput) Send(data *OutputData) error {
	if data == nil {
		return fmt.Errorf("output data is nil")
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal output: %w", err)
	}
	_, _, err = k.producer.SendMessage(&sarama.ProducerMessage{
		Topic: k.topic,
		Value: sarama.ByteEncoder(payload),
	})
	if err != nil {
		return fmt.Errorf("send kafka message: %w", err)
	}
	return nil
}

// Close flushes and closes the producer. Do not call it concurrently with Send.
func (k *KafkaOutput) Close() error { return k.producer.Close() }
