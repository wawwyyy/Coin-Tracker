package main

import (
	"testing"
	"time"
)

func TestPredictionInterval(t *testing.T) {
	for _, tc := range []struct {
		name, flag string
		want       time.Duration
	}{
		{"normal", "", 24 * time.Hour}, {"off", "0", 24 * time.Hour}, {"unknown", "true", 24 * time.Hour}, {"demo", "1", time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("COIN_TEST_TIMER", tc.flag)
			got := predictionInterval()
			if got != tc.want {
				t.Fatalf("interval %s, expected %s", got, tc.want)
			}
			t.Logf("interval=%s", got)
		})
	}
}

func TestDemoScope(t *testing.T) {
	t.Setenv("COIN_TEST_TIMER", "1")
	t.Setenv("COIN_TEST_CHAT", "101")
	if allowedChat(102) || allowedChat(-101) || !allowedChat(101) {
		t.Fatal("demo scope")
	}
	t.Setenv("COIN_TEST_CHAT", "")
	if allowedChat(101) {
		t.Fatal("missing recipient must fail closed")
	}
}
