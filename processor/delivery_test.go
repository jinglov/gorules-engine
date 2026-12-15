package processor

import (
	"errors"
	"testing"
	"time"

	"github.com/jinglov/gorules-engine/channel"
	"github.com/jinglov/gorules-engine/output"
	"github.com/jinglov/gorules-engine/rengine"
)

type captureOutput struct {
	sent chan *output.OutputData
	fail bool
}

func (c *captureOutput) Send(data *output.OutputData) error {
	c.sent <- data
	if c.fail {
		return errors.New("delivery failed")
	}
	return nil
}

func TestAsyncDelivery(t *testing.T) {
	sink := &captureOutput{sent: make(chan *output.OutputData, 2), fail: true}
	if err := output.Register("test-delivery", sink); err != nil {
		t.Fatal(err)
	}
	e := rengine.NewFilterEngine("deliverytest", false, true)
	p := NewOutputs("source", map[string]*OutputRule{"user": {KeyType: "user", Exec: "getSrc('user')"}}, e, "", &PushConfig{})
	ch := channel.NewChannel("delivery", 1, 1, 2)
	p.Start(ch, 1)
	for i := 0; i < 2; i++ {
		ch.OChan <- &channel.Output{SendTo: "test-delivery", Keys: []string{"user"}, Data: map[string]string{"user": "alice"}, ReasonCode: "risk", Expire: -1, TimeStart: time.Now()}
	}
	p.Exit(ch)
	if len(sink.sent) != 2 {
		t.Fatalf("expected two sends without engine retries, got %d", len(sink.sent))
	}
	result := <-sink.sent
	if result.Key != "alice" || result.DataSource != "source" {
		t.Fatalf("unexpected result: %+v", result)
	}
}
