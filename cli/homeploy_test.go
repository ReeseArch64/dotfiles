package main

import (
	"bytes"
	"errors"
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
	preparation := openMenu(t, openMenu(t, system, screenServer), screenVPSSetup)
	for _, group := range []struct {
		menu     model
		commands []string
	}{
		{openMenu(t, system, screenFish), []string{"fish"}},
		{openMenu(t, system, screenFastfetch), []string{"fastfetch"}},
		{openMenu(t, security, screenSSH), []string{"ssh"}},
		{openMenu(t, security, screenFirewall), []string{"firewall"}},
		{infra, []string{"docker", "dokploy", "cloudflared"}},
		{preparation, []string{"user"}},
		{openMenu(t, openMenu(t, system, screenServer), screenSwap), []string{"swap"}},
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

func TestHomePloyCloudflaredJoinsOnlyTheDokployNetwork(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cloudflared")
	var steps []string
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
			if !slices.Equal(args[1:3], []string{"inspect", "dokploy-network"}) {
				t.Fatalf("rede inesperada: %v", args)
			}
			return "dokploy-network", nil
		case "compose":
			if strings.Contains(input, "ports:") || strings.Contains(input, "@UID@") || strings.Contains(input, "homeploy-admin") || strings.Contains(input, "fixture") {
				t.Fatalf("Compose inseguro: %s", input)
			}
			steps = append(steps, args[slices.Index(args, "-")+1])
			return "", nil
		}
		t.Fatalf("comando inesperado: %v", args)
		return "", nil
	}}}
	readToken := func() ([]byte, error) { tokenReads++; return []byte(strings.Repeat("fixture", 16)), nil }
	for range 2 {
		if err := configureHomePloyCloudflared(&console, dir, readToken); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(steps, []string{"config", "up", "ps", "config", "up", "ps"}) || tokenReads != 1 {
		t.Fatalf("passos: %v, leituras de token: %d", steps, tokenReads)
	}
}

func TestHomePloyUserInstallsSudoThroughAPT(t *testing.T) {
	var calls []string
	c := sshConsole{commands: sshCommands{
		capture: func(string, ...string) (string, error) { return "", errors.New("ausente") },
		interactive: func(args ...string) error {
			calls = append(calls, strings.Join(args, " "))
			return nil
		},
	}}
	if err := ensureSudoAsRoot(&c, "ubuntu"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(calls, []string{"apt-get update", "apt-get install --yes -- sudo"}) {
		t.Fatalf("chamadas: %v", calls)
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
