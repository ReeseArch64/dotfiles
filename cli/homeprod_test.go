package main

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestHomeProdSecurityRoutes(t *testing.T) {
	menu := newMenuForOS("homeprod-alan", "arch")
	next, _ := menu.handleKey("2")
	security := next.(model)
	for _, tt := range []struct {
		key     string
		actions []string
	}{{"1", []string{"ssh", "generate"}}, {"2", []string{"firewall"}}} {
		next, _ := security.handleKey(tt.key)
		m := next.(model)
		var enabled []menuItem
		for _, item := range m.items() {
			if !item.disabled {
				enabled = append(enabled, item)
			}
		}
		if len(enabled) != len(tt.actions) {
			t.Fatalf("menu %v: %v", tt.actions, enabled)
		}
		for i, action := range tt.actions {
			args := actionArgs(m.profile.menuAction(enabled[i].action))
			if !slices.Equal(args, []string{"--homeprod", action}) || consoleActionForArgs(args) == nil {
				t.Fatalf("rota %s: %v", action, args)
			}
		}
	}
	for _, hostname := range []string{"homelab", "desktop", "laptop", "unknown"} {
		err := runHomeProdAction(identifyProfile(hostname), []string{"firewall"}, sshConsole{})
		if err == nil || !strings.Contains(err.Error(), "apenas no perfil HomeProd") {
			t.Fatalf("rota HomeProd aceita em %s: %v", hostname, err)
		}
	}
	err := runHomeProdAction(menu.profile, []string{"apply-dns", ""}, sshConsole{})
	if err == nil || (!strings.Contains(err.Error(), "ação administrativa HomeProd inválida") &&
		!strings.Contains(err.Error(), "exigem Arch Linux ou Ubuntu")) {
		t.Fatalf("subcomando administrativo indevido: %v", err)
	}
}

func TestHomeProdRejectsMatchInSSHIncludes(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "sshd_config")
	extra := filepath.Join(dir, "vendor.conf")
	sdkTestFile(t, main, "Include *.conf\nPort 2222\n")
	sdkTestFile(t, extra, "# Match User root\nPasswordAuthentication no\n")
	if err := checkHomeProdSSHConfig(main); err != nil {
		t.Fatal(err)
	}
	sdkTestFile(t, extra, "Match Address 2001:db8::/32\n    PasswordAuthentication yes\n")
	if err := checkHomeProdSSHConfig(main); err == nil || !strings.Contains(err.Error(), "vendor.conf") {
		t.Fatalf("permitiu um Match em arquivo incluído: %v", err)
	}
}

func TestHomeProdSSHConfigPreservesExistingSettings(t *testing.T) {
	device := identifyProfile("homeprod")
	original := []byte("Include /etc/ssh/sshd_config.d/*.conf\nPort 2222\n")
	config, err := serverSSHConfig(original, "alan", device)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(config, []byte("# BEGIN Dotfiles HomeProd SSH\n")) || !bytes.HasSuffix(config, original) ||
		verifyServerSSH(string(config), "alan") != nil {
		t.Fatalf("bloco gerenciado incorreto: %s", config)
	}
	reapplied, err := serverSSHConfig(config, "alan", device)
	if err != nil || !bytes.Equal(reapplied, config) {
		t.Fatalf("reaplicação não é idempotente: %s, %v", reapplied, err)
	}
}

func TestHomeProdSSHWaitsForAccessTest(t *testing.T) {
	c, key, _ := newSSHConsoleTest(t)
	c.input = bufio.NewReader(strings.NewReader(key + "\nn\n"))
	capture := c.commands.capture
	c.commands.capture = func(input string, args ...string) (string, error) {
		if slices.Equal(args, []string{"pacman", "-Q", "openssh"}) {
			return "openssh installed", nil
		}
		return capture(input, args...)
	}
	var calls [][]string
	c.commands.interactive = func(args ...string) error {
		calls = append(calls, args[3:5])
		return nil
	}
	if err := configureServerSSH(c, "alan", identifyProfile("homeprod"), "arch"); !errors.Is(err, errActionCanceled) {
		t.Fatalf("o endurecimento deveria esperar pela confirmação: %v", err)
	}
	if len(calls) != 1 || !slices.Equal(calls[0], []string{"--homeprod", "prepare-ssh"}) {
		t.Fatalf("etapas administrativas inesperadas: %v", calls)
	}
	sdkTestContent(t, filepath.Join(c.home, ".ssh", "authorized_keys"), key+"\n")
}

func TestHomeProdArchSSHDService(t *testing.T) {
	var calls []string
	commands := sshCommands{capture: func(_ string, args ...string) (string, error) {
		calls = append(calls, strings.Join(args, " "))
		return "", nil
	}}
	if err := prepareServerSSH(commands, "arch"); err != nil {
		t.Fatal(err)
	}
	want := []string{"install -d -m 0755 -- /run/sshd", "ssh-keygen -A", "sshd -t", "systemctl enable --now sshd.service"}
	if !slices.Equal(calls, want) {
		t.Fatalf("preparação Arch: %v", calls)
	}
	if service, socket := (networkStatus{serverOS: "arch"}).sshUnits(); service != "sshd.service" || socket != "" {
		t.Fatalf("unidades do Arch: %q, %q", service, socket)
	}
}

func TestHomeProdFirewallSessionAndConfirmation(t *testing.T) {
	for _, invalid := range []string{"", "invalid", "203.0.113.5 54321 192.0.2.9 0"} {
		if err := configureHomeProdFirewall(&sshConsole{}, invalid, "arch"); err == nil {
			t.Fatalf("sessão inválida aceita: %q", invalid)
		}
	}
	var output bytes.Buffer
	c := sshConsole{output: &output, ask: func(kind promptKind, label string) (string, error) {
		if kind != promptConfirm || !strings.Contains(label, "HTTP e HTTPS") {
			t.Fatalf("confirmação sem aviso: %v %q", kind, label)
		}
		return "", errActionCanceled
	}}
	if err := configureHomeProdFirewall(&c, "2001:db8::2 54321 2001:db8::1 2222", "arch"); !errors.Is(err, errActionCanceled) ||
		!strings.Contains(output.String(), "2222/TCP") {
		t.Fatalf("esperava confirmação usando a porta da sessão: %v, %q", err, &output)
	}
}

func TestHomeProdFirewallClosesOtherPortsAndRollsBack(t *testing.T) {
	const (
		ssh4 = "### tuple ### allow tcp 2222 0.0.0.0/0 any 0.0.0.0/0 in\n"
		ssh6 = "### tuple ### allow tcp 2222 ::/0 any ::/0 in\n"
		web4 = "### tuple ### allow tcp 443 0.0.0.0/0 any 0.0.0.0/0 in\n"
		out4 = "### tuple ### deny tcp 25 0.0.0.0/0 any 0.0.0.0/0 out\n"
		lan4 = "### tuple ### allow any any 0.0.0.0/0 any 10.0.0.0/8 in_eth0\n"
		web6 = "### tuple ### allow tcp 80 ::/0 any ::/0 in\n"
		fwd6 = "### tuple ### route:allow tcp 80 ::/0 any ::/0 in_eth0!out_eth1\n"
	)
	for _, scenario := range []string{"ok", "ativação falhou", "regra IPv6 ausente", "IPv6 desativado"} {
		t.Run(scenario, func(t *testing.T) {
			root := t.TempDir()
			defaults := filepath.Join(root, "defaults")
			ipv4, ipv6 := filepath.Join(root, "user.rules"), filepath.Join(root, "user6.rules")
			settings := "IPV6=yes\n"
			if scenario == "IPv6 desativado" {
				settings = "IPV6=no\n"
			}
			for path, data := range map[string]string{defaults: settings, filepath.Join(root, "ufw.conf"): "ENABLED=yes\n", ipv4: web4 + out4 + lan4, ipv6: web6 + fwd6} {
				sdkTestFile(t, path, data)
			}
			var calls []string
			commands := sshCommands{capture: func(_ string, args ...string) (string, error) {
				command := strings.Join(args, " ")
				if args[0] == "ufw" {
					calls = append(calls, command)
				}
				var err error
				switch command {
				case "ufw allow 2222/tcp":
					err = os.WriteFile(ipv4, []byte(web4+out4+lan4+ssh4), 0600)
					if err == nil && scenario != "regra IPv6 ausente" {
						err = os.WriteFile(ipv6, []byte(web6+fwd6+ssh6), 0600)
					}
				case "ufw --force delete 6":
					err = os.WriteFile(ipv6, []byte(web6+ssh6), 0600)
				case "ufw --force delete 5":
					err = os.WriteFile(ipv6, []byte(ssh6), 0600)
				case "ufw --force delete 3":
					err = os.WriteFile(ipv4, []byte(web4+out4+ssh4), 0600)
				case "ufw --force delete 1":
					err = os.WriteFile(ipv4, []byte(out4+ssh4), 0600)
				case "ufw --force enable":
					if scenario == "ativação falhou" {
						err = errors.New("falha simulada")
					}
				}
				return "", err
			}}
			f := firewall{configDir: root, defaults: defaults, commands: commands}
			err := f.applyHomeProd("2222")
			if (err == nil) != (scenario == "ok") {
				t.Fatalf("resultado inesperado: %v", err)
			}
			want := []string{"ufw allow 2222/tcp", "ufw --force delete 6", "ufw --force delete 5", "ufw --force delete 3", "ufw --force delete 1", "ufw default deny incoming", "ufw default deny routed", "ufw default allow outgoing", "ufw --force enable"}
			switch scenario {
			case "ok":
				sdkTestContent(t, ipv4, out4+ssh4)
				sdkTestContent(t, ipv6, ssh6)
			case "ativação falhou":
				want = append(want, "ufw reload")
			case "regra IPv6 ausente":
				want = []string{"ufw allow 2222/tcp", "ufw reload"}
			case "IPv6 desativado":
				want = nil
			}
			if !slices.Equal(calls, want) {
				t.Fatalf("comandos inesperados: %v", calls)
			}
			if scenario != "ok" {
				sdkTestContent(t, ipv4, web4+out4+lan4)
				sdkTestContent(t, ipv6, web6+fwd6)
			}
		})
	}
}
