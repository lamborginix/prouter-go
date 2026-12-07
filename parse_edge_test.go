package main

import (
	"strings"
	"testing"
)

func TestHandlerValidation(t *testing.T) {
	tests := []struct {
		name    string
		handler string
		wantErr bool
	}{
		{name: "lowercase", handler: "summarizer", wantErr: false},
		{name: "digits and dashes", handler: "handler-2", wantErr: false},
		{name: "underscore", handler: "deep_summary", wantErr: false},
		{name: "uppercase rejected", handler: "Summarizer", wantErr: true},
		{name: "space rejected", handler: "two words", wantErr: true},
		{name: "empty rejected", handler: "", wantErr: true},
		{name: "slash rejected", handler: "a/b", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateHandler(tc.handler)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateHandler(%q) error = %v, wantErr %v", tc.handler, err, tc.wantErr)
			}
		})
	}
}

func TestRoutePrefersLongestPrefix(t *testing.T) {
	rules, err := ParseRules(strings.NewReader("a = one\nabc = two\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	router := NewRouter(rules)
	if got := router.Route("abcdef").Handler; got != "two" {
		t.Fatalf("handler = %q, want %q", got, "two")
	}
}
