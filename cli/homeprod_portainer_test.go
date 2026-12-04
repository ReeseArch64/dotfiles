package main

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPortainerAccessRedirectMatchesApplication(t *testing.T) {
	for _, tt := range []struct {
		location string
		want     bool
	}{
		{"https://reesearch64-homeprod.cloudflareaccess.com/cdn-cgi/access/login/portainer.reesearch64.com?kid=fixture", true},
		{"https://reesearch64-homeprod.cloudflareaccess.com/cdn-cgi/access/login/uptime.reesearch64.com", false},
		{"https://other.cloudflareaccess.com/cdn-cgi/access/login/portainer.reesearch64.com", false},
		{"https://reesearch64-homeprod.cloudflareaccess.com.example.net/cdn-cgi/access/login/portainer.reesearch64.com", false},
	} {
		response := &http.Response{StatusCode: 302, Header: http.Header{"Location": {tt.location}}}
		if portainerAccessRedirect(response) != tt.want {
			t.Errorf("redirecionamento incorreto para %s", tt.location)
		}
	}
}

func TestHomeProdPortainerRequiresAccessAndPreservesLocalStack(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "portainer")
	token := strings.Repeat("fixture", 16)
	var calls []string
	var readCount int
	console := sshConsole{output: io.Discard,
		ask: func(promptKind, string) (string, error) { return "", nil },
		commands: sshCommands{capture: func(input string, args ...string) (string, error) {
			if !slices.Contains(args, "unix:///var/run/docker.sock") {
				t.Fatalf("Docker local não selecionado: %v", args)
			}
			if slices.Contains(args, "version") {
				return "29.10.1", nil
			}
			for _, setting := range []string{`"127.0.0.1:9443:9443"`, "portainer-data:/data", `["--trusted-origins", "https://portainer.reesearch64.com"]`, "file: ./cloudflared.token"} {
				if !strings.Contains(input, setting) {
					t.Errorf("configuração ausente no Compose: %s", setting)
				}
			}
			if strings.Contains(input, token) || strings.Contains(strings.Join(args, " "), token) || strings.Contains(input, "@UID@") || !slices.Contains(args, "homeprod-portainer") {
				t.Fatal("Compose expõe credencial ou não usa o projeto existente")
			}
			calls = append(calls, args[slices.Index(args, "-")+1])
			return "", nil
		}},
	}
	read := func() ([]byte, error) { readCount++; return []byte(token), nil }
	sentinel := errors.New("Access ausente")
	if err := configureHomeProdPortainer(&console, dir, func() error { return sentinel }, read); !errors.Is(err, sentinel) {
		t.Fatalf("falha de Access ignorada: %v", err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) || readCount != 0 || len(calls) != 0 {
		t.Fatal("alterações efetuadas antes de confirmar o Access")
	}
	for range 2 {
		if err := configureHomeProdPortainer(&console, dir, func() error { return nil }, read); err != nil {
			t.Fatal(err)
		}
	}
	if readCount != 1 || !slices.Equal(calls, []string{"config", "up", "ps", "config", "up", "ps"}) {
		t.Fatalf("ordem de execução: %v, leituras do token: %d", calls, readCount)
	}
	path := filepath.Join(dir, "cloudflared.token")
	sdkTestContent(t, path, token)
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("token não está privado: %v, %v", info, err)
	}
}
