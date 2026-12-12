package main

import (
	"fmt"
	"net"
	"testing"
)

func TestParseFlagsDefaults(t *testing.T) {
	opts, err := parseFlags([]string{})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if opts.browser {
		t.Errorf("expected browser default to be false, got true")
	}
	if opts.port != 8000 {
		t.Errorf("expected port default to be 8000, got %d", opts.port)
	}
	if opts.ref != "" {
		t.Errorf("expected ref default to be empty, got %q", opts.ref)
	}
	if opts.codebase {
		t.Errorf("expected codebase default to be false, got true")
	}
}

func TestParseFlagsCodebase(t *testing.T) {
	for _, arg := range []string{"-codebase", "--codebase"} {
		opts, err := parseFlags([]string{arg})
		if err != nil {
			t.Fatalf("expected no error for %s, got %v", arg, err)
		}
		if !opts.codebase {
			t.Errorf("expected codebase to be true with %s, got false", arg)
		}
	}
}

func TestParseFlagsBrowserOptIn(t *testing.T) {
	for _, arg := range []string{"-browser", "--browser"} {
		opts, err := parseFlags([]string{arg, "-port", "8080", "-ref", "main"})
		if err != nil {
			t.Fatalf("expected no error for %s, got %v", arg, err)
		}
		if !opts.browser {
			t.Errorf("expected browser to be true with %s, got false", arg)
		}
		if opts.port != 8080 {
			t.Errorf("expected port 8080, got %d", opts.port)
		}
		if opts.ref != "main" {
			t.Errorf("expected ref main, got %q", opts.ref)
		}
	}
}

func TestListenWithFallback(t *testing.T) {
	ephemeral, err := listenWithFallback(0)
	if err != nil {
		t.Fatalf("listenWithFallback(0) failed: %v", err)
	}
	ephemeralPort := ephemeral.Addr().(*net.TCPAddr).Port
	_ = ephemeral.Close()
	if ephemeralPort <= 0 {
		t.Fatalf("expected positive ephemeral port, got %d", ephemeralPort)
	}

	// Find an adjacent free pair (p, p+1), occupy p, and verify fallback binds p+1.
	var occupied net.Listener
	var occupiedPort int
	for attempt := 0; attempt < 20; attempt++ {
		l1, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("failed to allocate initial port: %v", err)
		}
		p := l1.Addr().(*net.TCPAddr).Port
		if p >= 65535 {
			_ = l1.Close()
			continue
		}
		l2, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p+1))
		if err != nil {
			_ = l1.Close()
			continue
		}
		_ = l2.Close()
		occupied = l1
		occupiedPort = p
		break
	}
	if occupied == nil {
		t.Fatalf("could not reserve adjacent free ports for fallback test")
	}
	defer occupied.Close()

	fallback, err := listenWithFallback(occupiedPort)
	if err != nil {
		t.Fatalf("listenWithFallback(%d) failed: %v", occupiedPort, err)
	}
	defer fallback.Close()

	gotPort := fallback.Addr().(*net.TCPAddr).Port
	if gotPort != occupiedPort+1 {
		t.Errorf("expected fallback port %d, got %d", occupiedPort+1, gotPort)
	}
}
