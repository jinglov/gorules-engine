// Package output defines output destinations for asynchronously processed results.
package output

import (
	"fmt"
	"sync"
)

// Output delivers a result. Implementations must support concurrent calls and
// own their retry and lifecycle policies. Data and its Ext map must be treated
// as read-only; implementations should copy them before modifying them.
type Output interface {
	Send(data *OutputData) error
}

// OutputData is a rule match after output processing.
type OutputData struct {
	DataSource     string            `json:"data_source"`
	Cid            string            `json:"cid"`
	ReasonCode     string            `json:"reason_code"`
	TagCode        int               `json:"tag_code"`
	IsGlobal       bool              `json:"is_global"`
	Key            string            `json:"key"`
	KeyType        string            `json:"key_type"`
	Timestamp      int64             `json:"timestamp"`
	DataTimestamp  int64             `json:"data_timestamp"`
	StartTimestamp int64             `json:"start_timestamp"`
	EndTimestamp   int64             `json:"end_timestamp"`
	Ext            map[string]string `json:"ext"`
}

var registry = struct {
	sync.RWMutex
	outputs map[string]Output
}{outputs: make(map[string]Output)}

// Register registers an output destination by its logical name.
func Register(name string, out Output) error {
	if name == "" || out == nil {
		return fmt.Errorf("output name and implementation are required")
	}
	registry.Lock()
	defer registry.Unlock()
	if _, exists := registry.outputs[name]; exists {
		return fmt.Errorf("output %q already registered", name)
	}
	registry.outputs[name] = out
	return nil
}

// Get returns the registered output destination, if present.
func Get(name string) (Output, bool) {
	registry.RLock()
	defer registry.RUnlock()
	out, ok := registry.outputs[name]
	return out, ok
}
