package output

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Shopify/sarama"
)

type fakeKafkaProducer struct {
	message *sarama.ProducerMessage
	err     error
	closed  bool
}

func (p *fakeKafkaProducer) SendMessage(msg *sarama.ProducerMessage) (int32, int64, error) {
	p.message = msg
	return 0, 0, p.err
}
func (p *fakeKafkaProducer) Close() error { p.closed = true; return p.err }

func TestKafkaOutputSend(t *testing.T) {
	p := &fakeKafkaProducer{}
	out := &KafkaOutput{topic: "risk", producer: p}
	if err := out.Send(&OutputData{Key: "user-1", ReasonCode: "R1"}); err != nil {
		t.Fatal(err)
	}
	if p.message.Topic != "risk" {
		t.Fatalf("unexpected topic: %q", p.message.Topic)
	}
	payload, err := p.message.Value.Encode()
	if err != nil {
		t.Fatal(err)
	}
	var result OutputData
	if err := json.Unmarshal(payload, &result); err != nil {
		t.Fatal(err)
	}
	if result.Key != "user-1" || result.ReasonCode != "R1" {
		t.Fatalf("unexpected payload: %+v", result)
	}
	if err := out.Send(nil); err == nil {
		t.Fatal("expected error for nil data")
	}
	p.err = errors.New("broker failed")
	if err := out.Send(&OutputData{}); err == nil || !strings.Contains(err.Error(), "broker failed") {
		t.Fatalf("unexpected send error: %v", err)
	}
	if err := out.Close(); !errors.Is(err, p.err) || !p.closed {
		t.Fatalf("unexpected close result: %v", err)
	}
}

func TestNewKafkaOutputRequiresConfig(t *testing.T) {
	if _, err := NewKafkaOutput(nil, "topic", nil); err == nil {
		t.Fatal("expected missing brokers error")
	}
	if _, err := NewKafkaOutput([]string{"localhost:9092"}, "", nil); err == nil {
		t.Fatal("expected missing topic error")
	}
}
