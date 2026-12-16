package output

import (
	"sync"
	"testing"
)

type testOutput struct{}

func (testOutput) Send(*OutputData) error { return nil }

func TestRegister(t *testing.T) {
	if err := Register("", testOutput{}); err == nil {
		t.Fatal("empty name accepted")
	}
	if err := Register("nil", nil); err == nil {
		t.Fatal("nil output accepted")
	}
	if err := Register("test-register", testOutput{}); err != nil {
		t.Fatal(err)
	}
	if err := Register("test-register", testOutput{}); err == nil {
		t.Fatal("duplicate accepted")
	}
	if _, ok := Get("test-register"); !ok {
		t.Fatal("registered output not found")
	}
	if _, ok := Get("not-registered"); ok {
		t.Fatal("unexpected output")
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				Get("test-register")
			}
		}()
	}
	wg.Wait()
}
