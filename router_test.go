package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseRules(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []Rule
		wantErr string
	}{
		{name: "single rule", input: "sum = summarizer\n", want: []Rule{{Prefix: "sum", Handler: "summarizer"}}},
		{name: "comments and blank lines", input: "# routes\n\n; note\ncode = codegen\n", want: []Rule{{Prefix: "code", Handler: "codegen"}}},
		{name: "spaces around the equals sign", input: "  chat  =  chatter  \n", want: []Rule{{Prefix: "chat", Handler: "chatter"}}},
		{name: "duplicate prefix", input: "a = one\na = two\n", wantErr: "duplicate prefix"},
		{name: "missing separator", input: "just-a-word\n", wantErr: "expected prefix = handler"},
		{name: "empty prefix", input: "= handler\n", wantErr: "empty prefix"},
		{name: "handler with a space", input: "a = bad handler\n", wantErr: "unsupported character"},
		{name: "no rules at all", input: "# nothing here\n", wantErr: "no rules found"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseRules(strings.NewReader(tc.input))
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %d rules, want %d", len(got), len(tc.want))
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("rule %d = %+v, want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestRoute(t *testing.T) {
	router := NewRouter([]Rule{
		{Prefix: "sum", Handler: "summarizer"},
		{Prefix: "sum:long", Handler: "deep_summary"},
		{Prefix: "code", Handler: "codegen"},
	})
	tests := []struct {
		name       string
		prompt     string
		wantHandle string
		wantPrefix string
		wantMatch  bool
	}{
		{name: "short prefix", prompt: "sum this thread", wantHandle: "summarizer", wantPrefix: "sum", wantMatch: true},
		{name: "longest prefix wins", prompt: "sum:long article", wantHandle: "deep_summary", wantPrefix: "sum:long", wantMatch: true},
		{name: "no match", prompt: "translate hello", wantHandle: "fallback", wantMatch: false},
		{name: "case sensitive", prompt: "SUM this", wantHandle: "fallback", wantMatch: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := router.Route(tc.prompt)
			if got.Handler != tc.wantHandle {
				t.Errorf("handler = %q, want %q", got.Handler, tc.wantHandle)
			}
			if got.Prefix != tc.wantPrefix {
				t.Errorf("prefix = %q, want %q", got.Prefix, tc.wantPrefix)
			}
			if got.Matched != tc.wantMatch {
				t.Errorf("matched = %v, want %v", got.Matched, tc.wantMatch)
			}
			if got.Prompt != tc.prompt {
				t.Errorf("prompt = %q, want %q", got.Prompt, tc.prompt)
			}
		})
	}
}

func TestWriteDecision(t *testing.T) {
	var buf bytes.Buffer
	d := Decision{Prefix: "code", Handler: "codegen", Prompt: "code: sort a list", Matched: true}
	if err := WriteDecision(&buf, d); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "match handler=codegen prefix=\"code\" prompt=\"code: sort a list\"\n"
	if buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
}

func TestWriteDecisionFallback(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteDecision(&buf, Decision{Handler: "fallback", Prompt: "hello"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(buf.String(), "fallback ") {
		t.Fatalf("got %q, want a fallback line", buf.String())
	}
}
