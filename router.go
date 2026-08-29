package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Rule binds a prompt prefix to a named handler.
type Rule struct {
	Prefix  string
	Handler string
}

// Decision is the routing outcome for one prompt.
type Decision struct {
	Prefix  string
	Handler string
	Prompt  string
	Matched bool
}

// ParseRules reads "prefix = handler" lines from an ini-style file.
// Blank lines and lines starting with # or ; are ignored.
func ParseRules(r io.Reader) ([]Rule, error) {
	scanner := bufio.NewScanner(r)
	rules := make([]Rule, 0, 8)
	seen := make(map[string]bool)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") || strings.HasPrefix(text, ";") {
			continue
		}
		parts := strings.SplitN(text, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("line %d: expected prefix = handler", line)
		}
		prefix := strings.TrimSpace(parts[0])
		handler := strings.TrimSpace(parts[1])
		if prefix == "" {
			return nil, fmt.Errorf("line %d: empty prefix", line)
		}
		if err := validateHandler(handler); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if seen[prefix] {
			return nil, fmt.Errorf("line %d: duplicate prefix %q", line, prefix)
		}
		seen[prefix] = true
		rules = append(rules, Rule{Prefix: prefix, Handler: handler})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(rules) == 0 {
		return nil, errors.New("no rules found")
	}
	return rules, nil
}

// validateHandler keeps handler names shell and log friendly.
func validateHandler(name string) error {
	if name == "" {
		return errors.New("empty handler")
	}
	for _, ch := range name {
		switch {
		case ch >= 'a' && ch <= 'z':
		case ch >= '0' && ch <= '9':
		case ch == '_' || ch == '-':
		default:
			return fmt.Errorf("handler %q has unsupported character %q", name, ch)
		}
	}
	return nil
}

// Router matches prompts against rules, longest prefix first.
type Router struct {
	rules []Rule
}

// NewRouter copies the rules and orders them by descending prefix length.
func NewRouter(rules []Rule) *Router {
	ordered := append([]Rule(nil), rules...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if len(ordered[i].Prefix) != len(ordered[j].Prefix) {
			return len(ordered[i].Prefix) > len(ordered[j].Prefix)
		}
		return ordered[i].Prefix < ordered[j].Prefix
	})
	return &Router{rules: ordered}
}

// Route returns the decision for prompt, falling back when nothing matches.
func (rt *Router) Route(prompt string) Decision {
	for _, rule := range rt.rules {
		if strings.HasPrefix(prompt, rule.Prefix) {
			return Decision{Prefix: rule.Prefix, Handler: rule.Handler, Prompt: prompt, Matched: true}
		}
	}
	return Decision{Handler: "fallback", Prompt: prompt}
}

// Len reports how many rules the router holds.
func (rt *Router) Len() int {
	return len(rt.rules)
}

// WriteDecision writes one human readable line per decision.
func WriteDecision(w io.Writer, d Decision) error {
	status := "fallback"
	if d.Matched {
		status = "match"
	}
	_, err := fmt.Fprintf(w, "%s handler=%s prefix=%q prompt=%q\n", status, d.Handler, d.Prefix, d.Prompt)
	return err
}
