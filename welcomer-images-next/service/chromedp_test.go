package service

import (
	"testing"
	"time"
)

func TestHardcodedPool(t *testing.T) {
	pool := NewHardcodedPool("http://renderer:9222")
	if got, err := pool.Get(); err != nil || got != "http://renderer:9222" {
		t.Fatalf("Get() = (%q, %v)", got, err)
	}
	pool.Return("ignored")
	if got, err := pool.Get(); err != nil || got != "http://renderer:9222" {
		t.Fatalf("Get() after Return() = (%q, %v)", got, err)
	}
}

func TestURLPoolGetAndReturn(t *testing.T) {
	pool := NewURLPool([]string{"first", "second"})
	for _, want := range []string{"first", "second"} {
		if got, err := pool.Get(); err != nil || got != want {
			t.Fatalf("Get() = (%q, %v), want %q", got, err, want)
		}
	}

	result := make(chan string, 1)
	go func() {
		got, err := pool.Get()
		if err != nil {
			result <- "error: " + err.Error()
			return
		}
		result <- got
	}()
	pool.Return("returned")
	select {
	case got := <-result:
		if got != "returned" {
			t.Fatalf("Get() after Return() = %q, want returned", got)
		}
	case <-time.After(time.Second):
		t.Fatal("Get() remained blocked after Return()")
	}
}
