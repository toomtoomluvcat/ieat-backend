package session

import (
	"testing"
	"time"
)

func TestSession(t *testing.T) {
	m := New("test-secret")
	token := m.Create(42)

	if id, err := m.Verify(token); err != nil || id != 42 {
		t.Fatalf("Verify = %d, %v", id, err)
	}

	bad := map[string]string{
		"empty":        "",
		"garbage":      "abc.def",
		"tampered":     "x" + token,
		"other secret": New("another-secret").Create(42),
		"expired":      m.create(42, time.Now().Add(-time.Second)),
	}
	for name, tok := range bad {
		if _, err := m.Verify(tok); err == nil {
			t.Errorf("%s: token must be rejected", name)
		}
	}
}
