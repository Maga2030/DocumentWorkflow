package auth

import (
	"strings"
	"testing"
	"time"
)

const secret = "0123456789abcdef0123456789abcdef"

func TestIssueAndParse(t *testing.T) {
	m := NewManager(secret, time.Hour)
	tok, exp, err := m.Issue(42)
	if err != nil || exp != 3600 {
		t.Fatal(err, exp)
	}
	if id, err := m.Parse(tok); err != nil || id != 42 {
		t.Fatalf("id=%d err=%v", id, err)
	}
}

func TestRejectsExpiredTamperedAndForeignSecret(t *testing.T) {
	tok, _, _ := NewManager(secret, -time.Minute).Issue(1)
	if _, err := NewManager(secret, time.Hour).Parse(tok); err == nil {
		t.Fatal("просроченный токен принят")
	}
	good, _, _ := NewManager(secret, time.Hour).Issue(1)
	if _, err := NewManager(secret, time.Hour).Parse(good[:len(good)-2] + "xx"); err == nil {
		t.Fatal("подделанный токен принят")
	}
	other, _, _ := NewManager(strings.Repeat("z", 32), time.Hour).Issue(1)
	if _, err := NewManager(secret, time.Hour).Parse(other); err == nil {
		t.Fatal("токен с чужим секретом принят")
	}
}
