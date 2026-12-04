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

func TestHomeProdKumaDeploysEmbeddedStackWithoutPassingToken(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".config", "dotfiles", "uptime-kuma")
	legacy := filepath.Join(home, "services", "homeprod-kuma", "secrets", "cloudflared.token")
	if err := os.MkdirAll(filepath.Dir(legacy), 0700); err != nil {
		t.Fatal(err)
	}
	token := strings.Repeat("fixture", 16)
	if err := os.WriteFile(legacy, []byte(token+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var calls []string
	var output bytes.Buffer
	c := sshConsole{
		home: home, output: &output,
		ask: func(promptKind, string) (string, error) { return "", nil },
		commands: sshCommands{capture: func(input string, args ...string) (string, error) {
			if strings.Contains(input, token) || strings.Contains(strings.Join(args, " "), token) {
				t.Fatal("token exposto ao executar Docker Compose")
			}
			prefix := []string{"env", "-u", "DOCKER_CONTEXT", "docker", "--host", "unix:///var/run/docker.sock"}
			if len(args) < len(prefix) || !slices.Equal(args[:len(prefix)], prefix) {
				t.Fatalf("Docker local não foi selecionado: %v", args)
			}
			args = args[len(prefix):]
			if args[0] == "version" {
				return "29.10.1\n", nil
			}
			if slices.Equal(args, []string{"network", "inspect", "homeprod-n8n-ingress", "--format", "{{.Driver}} {{.Scope}} {{.Internal}}"}) {
				return "bridge local false\n", nil
			}
			compose := []string{"compose", "--project-name", "homeprod-kuma", "--project-directory", dir, "--env-file", "/dev/null", "-f", "-"}
			if len(args) < len(compose) || !slices.Equal(args[:len(compose)], compose) {
				t.Fatalf("argumentos do Compose: %v", args)
			}
			if !strings.Contains(input, `"127.0.0.1:3001:3001"`) || !strings.Contains(input, "kuma-data:/app/data") ||
				!strings.Contains(input, "file: ./cloudflared.token") || !strings.Contains(input, "networks: [default, n8n_ingress]") || strings.Contains(input, "@UID@") {
				t.Fatal("configuração embutida incompleta")
			}
			calls = append(calls, strings.Join(args[len(compose):], " "))
			return "", nil
		}},
	}
	readToken := func() ([]byte, error) { t.Fatal("deveria reaproveitar o token"); return nil, nil }
	for range 2 {
		if err := configureHomeProdKuma(&c, dir, func() error { return nil }, readToken); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(calls, []string{"config --quiet", "up -d", "ps", "config --quiet", "up -d", "ps"}) {
		t.Fatalf("ordem de execução: %v", calls)
	}
	path := filepath.Join(dir, "cloudflared.token")
	sdkTestContent(t, path, token)
	sdkTestContent(t, legacy, token+"\n")
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("permissões do token incorretas: %v, %v", info, err)
	}
	if strings.Contains(output.String(), token) {
		t.Fatal("token exibido no menu")
	}
}

func TestHomeProdKumaStopsBeforeWritesWhenRequirementsFail(t *testing.T) {
	for _, tt := range []struct {
		name, version, errorText string
		confirm, access          error
	}{
		{name: "cancelar", confirm: errActionCanceled},
		{name: "Docker antigo", version: "27.5.0", errorText: "28 ou mais novo"},
		{name: "Access indisponível", version: "29.0.0", access: errors.New("Access sem redirecionamento"), errorText: "sem redirecionamento"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "privado")
			c := sshConsole{
				output: io.Discard,
				ask:    func(promptKind, string) (string, error) { return "", tt.confirm },
				commands: sshCommands{capture: func(_ string, args ...string) (string, error) {
					if tt.confirm != nil || !slices.Contains(args, "version") {
						t.Fatalf("comando indevido: %v", args)
					}
					return tt.version, nil
				}},
			}
			err := configureHomeProdKuma(&c, dir, func() error { return tt.access }, func() ([]byte, error) {
				t.Fatal("token não devia ser lido")
				return nil, nil
			})
			if err == nil || (tt.confirm != nil && !errors.Is(err, tt.confirm)) || !strings.Contains(err.Error(), tt.errorText) {
				t.Fatalf("erro inesperado: %v", err)
			}
			if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("diretório criado antes de validar requisitos: %v", err)
			}
		})
	}
}

func TestKumaTokenRejectsPublicFileAndSymlink(t *testing.T) {
	dir := t.TempDir()
	public := filepath.Join(dir, "public.token")
	if err := os.WriteFile(public, []byte(strings.Repeat("fixture", 16)), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(public, 0644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "cloudflared.token")
	if err := os.Symlink(public, link); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{public, link} {
		if _, err := readPrivateTunnelToken(path); err == nil {
			t.Errorf("token inseguro aceito: %s", path)
		}
	}
}

func TestKumaAccessRedirectRequiresCloudflareLogin(t *testing.T) {
	for _, tt := range []struct {
		status int
		url    string
		ok     bool
	}{
		{302, "https://team.cloudflareaccess.com/cdn-cgi/access/login/uptime.reesearch64.com", true},
		{302, "https://team.cloudflareaccess.com.example.net/cdn-cgi/access/login/", false},
		{302, "https://team.cloudflareaccess.com/elsewhere", false},
		{302, "http://team.cloudflareaccess.com/cdn-cgi/access/login/", false},
		{200, "https://team.cloudflareaccess.com/cdn-cgi/access/login/", false},
	} {
		response := &http.Response{StatusCode: tt.status, Header: http.Header{"Location": {tt.url}}}
		if cloudflareAccessRedirect(response) != tt.ok {
			t.Errorf("redirecionamento %v com status %d", tt.url, tt.status)
		}
	}
}
