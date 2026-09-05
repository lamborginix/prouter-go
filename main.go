package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const usage = `prouter routes prompt requests to named handlers.

usage:
  prouter serve --rules routes.ini [--log decisions.log]
  prouter check --rules routes.ini
  prouter match --rules routes.ini "sum this thread"

serve reads prompts from stdin, one per line, and prints one decision per line.`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	switch args[0] {
	case "serve":
		return serve(args[1:], stdin, stdout, stderr)
	case "check":
		return check(args[1:], stdout, stderr)
	case "match":
		return match(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprintln(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n%s\n", args[0], usage)
		return 2
	}
}

func loadRouter(path string) (*Router, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rules, err := ParseRules(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return NewRouter(rules), nil
}

func serve(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rulesPath := fs.String("rules", "routes.ini", "path to the rules file")
	logPath := fs.String("log", "", "append decisions to this file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	router, err := loadRouter(*rulesPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	out := stdout
	if *logPath != "" {
		logFile, err := os.OpenFile(*logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		defer logFile.Close()
		out = io.MultiWriter(stdout, logFile)
	}
	scanner := bufio.NewScanner(stdin)
	for scanner.Scan() {
		prompt := scanner.Text()
		if prompt == "" {
			continue
		}
		if err := WriteDecision(out, router.Route(prompt)); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func check(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rulesPath := fs.String("rules", "routes.ini", "path to the rules file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	router, err := loadRouter(*rulesPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintf(stdout, "ok %d rules\n", router.Len())
	return 0
}

func match(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("match", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rulesPath := fs.String("rules", "routes.ini", "path to the rules file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	prompt := strings.Join(fs.Args(), " ")
	if prompt == "" {
		fmt.Fprintln(stderr, "match needs a prompt")
		return 2
	}
	router, err := loadRouter(*rulesPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := WriteDecision(stdout, router.Route(prompt)); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
