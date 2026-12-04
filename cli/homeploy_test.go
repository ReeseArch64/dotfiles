package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestHomePloyMenuCatalog(t *testing.T) {
	menu := newMenuForOS("homeploy-alan", "ubuntu")
	system := openMenu(t, menu, screenSystem)
	security := openMenu(t, menu, screenSecurity)
	infra := openMenu(t, menu, screenPloyInfra)
	services := openMenu(t, menu, screenPloyServices)
	for _, group := range []struct {
		menu     model
		commands []string
	}{
		{openMenu(t, system, screenFish), []string{"fish"}},
		{openMenu(t, system, screenFastfetch), []string{"fastfetch"}},
		{openMenu(t, security, screenSSH), []string{"ssh"}},
		{openMenu(t, security, screenFirewall), []string{"firewall"}},
		{infra, []string{"docker", "dokploy", "cloudflared"}},
		{services, []string{"cloudbeaver", "mailpit"}},
		{openMenu(t, services, screenPloyData), []string{"postgresql", "mysql", "rabbitmq", "redis"}},
	} {
		var found []string
		for _, item := range group.menu.items() {
			if item.action == "" {
				continue
			}
			args := actionArgs(menu.profile.menuAction(item.action))
			if item.disabled || len(args) != 2 || args[0] != "--homeploy" || consoleActionForArgs(args) == nil {
				t.Fatalf("ação inválida em %s: %v", screenTitle(group.menu.screen), args)
			}
			found = append(found, args[1])
		}
		if !slices.Equal(found, group.commands) {
			t.Fatalf("ações em %s: %v; esperado %v", screenTitle(group.menu.screen), found, group.commands)
		}
	}
	config, err := serverSSHConfig([]byte("Port 22\n"), "usuario", menu.profile)
	if err != nil || verifyServerSSH(string(config), "usuario") != nil {
		t.Fatalf("política SSH: %s, %v", config, err)
	}
	again, err := serverSSHConfig(config, "usuario", menu.profile)
	if err != nil || !bytes.Equal(config, again) {
		t.Fatal("o bloco SSH HomePloy não deve se duplicar")
	}
}

func TestHomePloyServicesUseLocalSwarmAndPrivateCompose(t *testing.T) {
	for _, service := range homePloyServices {
		t.Run(service.id, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), service.id)
			const tokenFixture = "fixture"
			var calls, created []string
			var registrations int
			var tokenReads int
			console := sshConsole{output: io.Discard, commands: sshCommands{capture: func(input string, args ...string) (string, error) {
				prefix := homePloyDocker()
				if len(args) <= len(prefix) || !slices.Equal(args[:len(prefix)], prefix) {
					t.Fatalf("Docker local não selecionado: %v", args)
				}
				args = args[len(prefix):]
				switch args[0] {
				case "info":
					return "active true", nil
				case "network":
					if args[1] == "create" {
						if !slices.Equal(args[2:len(args)-1], []string{"--driver", "overlay", "--attachable", "--internal"}) {
							t.Fatalf("criação de rede insegura: %v", args)
						}
						created = append(created, args[len(args)-1])
						return "new", nil
					}
					name := args[2]
					if name != "dokploy-network" && !slices.Contains(created, name) {
						return "", errors.New("rede inexistente")
					}
					return fmt.Sprintf(`{"Name":%q,"Driver":"overlay","Scope":"swarm","Attachable":true,"Internal":%t}`, name, name != "dokploy-network"), nil
				case "ps", "volume":
					return "", nil
				case "compose":
					if strings.Contains(input, "ports:") || strings.Contains(input, "@UID@") || strings.Contains(input, tokenFixture) || !slices.Contains(args, "homeploy-"+service.id) {
						t.Fatalf("Compose inseguro ou projeto incorreto: %v", args)
					}
					calls = append(calls, args[slices.Index(args, "-")+1])
					return "", nil
				default:
					t.Fatalf("comando inesperado: %v", args)
					return "", nil
				}
			}}}
			readToken := func() ([]byte, error) { tokenReads++; return []byte(strings.Repeat(tokenFixture, 16)), nil }
			register := func(template string, credentials []byte) error {
				registrations++
				if strings.Contains(template, "ports:") || !strings.Contains(template, "external: true") {
					t.Fatal("Compose com porta pública ou sem redes e volumes externos")
				}
				if (len(credentials) != 0) != (len(service.passwords) != 0) {
					t.Fatal("credencial inicial ausente ou inesperada")
				}
				return nil
			}
			for range 2 {
				if err := configureHomePloyService(&console, service, dir, readToken, register); err != nil {
					t.Fatal(err)
				}
			}
			if service.id == "cloudflared" {
				if registrations != 0 || !slices.Equal(calls, []string{"config", "up", "ps", "config", "up", "ps"}) {
					t.Fatalf("passos do conector: %v, cadastros: %d", calls, registrations)
				}
			} else if registrations != 2 || len(calls) != 0 {
				t.Fatalf("serviço subiu fora do Dokploy: %v, cadastros: %d", calls, registrations)
			}
			if (service.id == "cloudflared" && tokenReads != 1) || (service.id != "cloudflared" && tokenReads != 0) {
				t.Fatalf("leituras de token: %d", tokenReads)
			}
			if len(service.passwords) != 0 {
				path := filepath.Join(dir, "credentials.env")
				info, err := os.Stat(path)
				if err != nil || info.Mode().Perm() != 0600 {
					t.Fatalf("credenciais não estão privadas: %v, %v", info, err)
				}
				if err := os.Chmod(path, 0644); err != nil {
					t.Fatal(err)
				}
				if err := ensureHomePloyCredentials(dir, service.passwords); err == nil {
					t.Fatal("arquivo público aceito")
				}
			}
		})
	}
}

func TestHomePloyRefusesToRegenerateCredentialsForExistingVolume(t *testing.T) {
	commands := sshCommands{capture: func(string, ...string) (string, error) { return "homeploy-postgresql_data\n", nil }}
	dir := t.TempDir()
	if err := checkHomePloyCredentialRestore(commands, "postgresql", dir); err == nil || !strings.Contains(err.Error(), "restaure") {
		t.Fatalf("volume existente sem credenciais aceito: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "credentials.env")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("credenciais substituídas")
	}
}

func TestDokployInstallerRequiresUnusedDocker(t *testing.T) {
	for _, tt := range []struct {
		state, containers string
		configExists, ok  bool
	}{
		{state: "active"},
		{state: "inactive", containers: "abc"},
		{state: "inactive", configExists: true},
		{state: "inactive", ok: true},
	} {
		path := filepath.Join(t.TempDir(), "dokploy")
		if tt.configExists {
			if err := os.Mkdir(path, 0700); err != nil {
				t.Fatal(err)
			}
		}
		commands := sshCommands{capture: func(_ string, args ...string) (string, error) {
			if slices.Contains(args, "info") {
				return tt.state, nil
			}
			if tt.state != "inactive" || !slices.Contains(args, "ps") {
				t.Fatalf("ação inesperada: %v", args)
			}
			return tt.containers, nil
		}}
		if err := dokployNewHost(commands, path); (err == nil) != tt.ok {
			t.Fatalf("estado %v: %v", tt, err)
		}
	}
}
