package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPaperclipRequiresItsOwnCloudflareApplication(t *testing.T) {
	for _, tt := range []struct {
		location string
		allowed  bool
	}{
		{"https://reesearch64-homeprod.cloudflareaccess.com/cdn-cgi/access/login/paperclip.reesearch64.com?kid=test", true},
		{"https://reesearch64-homeprod.cloudflareaccess.com/cdn-cgi/access/login/uptime.reesearch64.com", false},
		{"https://other.cloudflareaccess.com/cdn-cgi/access/login/paperclip.reesearch64.com", false},
	} {
		resp := &http.Response{StatusCode: 302, Header: http.Header{"Location": {tt.location}}}
		if got := paperclipAccessRedirect(resp); got != tt.allowed {
			t.Errorf("resultado=%t para %s", got, tt.location)
		}
	}
}

func TestPaperclipComposeReusesSecretsAndNeverMountsHostCredentials(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "paperclip")
	var steps []string
	c := sshConsole{output: io.Discard, commands: sshCommands{capture: func(input string, args ...string) (string, error) {
		switch {
		case slices.Contains(args, "version"):
			return "29.0.0", nil
		case slices.Contains(args, "volume"):
			return "", nil
		case slices.Contains(args, "inspect") && slices.Contains(args, kumaConnector):
			return paperclipNetwork, nil
		case slices.Contains(args, "network") && slices.Contains(args, "inspect"):
			return "bridge local false", nil
		case slices.Contains(args, "compose"):
			for _, forbidden := range []string{"ports:", "docker.sock", "~/.ssh", "~/.gnupg", "GH_TOKEN", "seccomp:unconfined", "CAP_SYS_ADMIN", "@PAPERCLIP_SECCOMP@"} {
				if strings.Contains(input, forbidden) {
					t.Fatalf("configuração expõe %s", forbidden)
				}
			}
			if !strings.Contains(input, "./paperclip.env") || !strings.Contains(input, "data:/paperclip") || !strings.Contains(input, "seccomp:"+filepath.Join(dir, "codex-seccomp.json")) {
				t.Fatal("Compose não usa credenciais privadas e volume persistente")
			}
			steps = append(steps, args[slices.Index(args, "-")+1])
			return "", nil
		}
		t.Fatalf("comando inesperado: %v", args)
		return "", nil
	}}}
	sentinel := errors.New("Access ausente")
	if err := configureHomeProdPaperclip(&c, dir, func() error { return sentinel }); !errors.Is(err, sentinel) {
		t.Fatalf("falta de proteção ignorada: %v", err)
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("configuração criada antes de verificar Access")
	}
	path := filepath.Join(dir, "paperclip.env")
	var first []byte
	for i := range 2 {
		if err := configureHomeProdPaperclip(&c, dir, func() error { return nil }); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = data
		} else if !bytes.Equal(first, data) {
			t.Fatal("reaplicação mudou os segredos")
		}
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("arquivo não privado: %v, %v", info, err)
	}
	if !slices.Equal(steps, []string{"config", "up", "ps", "config", "up", "ps"}) {
		t.Fatalf("sequência do Compose: %v", steps)
	}
}
