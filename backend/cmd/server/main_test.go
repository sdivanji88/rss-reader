package main

import "testing"

func TestEnvOrReturnsFallbackWhenUnset(t *testing.T) {
	key := "RSS_READER_TEST_ENV_OR"
	t.Setenv(key, "")

	got := envOr(key, "fallback-value")
	if got != "fallback-value" {
		t.Fatalf("expected fallback value, got %q", got)
	}
}

func TestEnvOrReturnsEnvValueWhenSet(t *testing.T) {
	key := "RSS_READER_TEST_ENV_OR_SET"
	t.Setenv(key, "configured-value")

	got := envOr(key, "fallback-value")
	if got != "configured-value" {
		t.Fatalf("expected configured value, got %q", got)
	}
}

func TestServerAddress(t *testing.T) {
	if got := serverAddress("9080"); got != "127.0.0.1:9080" {
		t.Fatalf("unexpected listener %q", got)
	}
}
