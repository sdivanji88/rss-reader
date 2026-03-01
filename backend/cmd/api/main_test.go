package main

import "testing"

func TestEnvOrDefaultReturnsFallbackWhenUnset(t *testing.T) {
	key := "RSS_READER_TEST_ENV_OR_DEFAULT"
	t.Setenv(key, "")

	got := envOrDefault(key, "fallback-value")
	if got != "fallback-value" {
		t.Fatalf("expected fallback value, got %q", got)
	}
}

func TestEnvOrDefaultReturnsEnvValueWhenSet(t *testing.T) {
	key := "RSS_READER_TEST_ENV_OR_DEFAULT_SET"
	t.Setenv(key, "configured-value")

	got := envOrDefault(key, "fallback-value")
	if got != "configured-value" {
		t.Fatalf("expected configured value, got %q", got)
	}
}
