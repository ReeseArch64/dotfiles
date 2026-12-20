package main

import (
	"bytes"
	"strings"
	"testing"
)

var commandProfiles = []struct{ hostname, osID string }{
	{"desktop", "cachyos"}, {"desktop", "arch"}, {"laptop", "omarchy"},
	{"homeprod", "arch"}, {"homeprod", "ubuntu"}, {"homelab", "ubuntu"}, {"homeploy", "ubuntu"},
}

func TestDirectCommandsMatchTheMenu(t *testing.T) {
	for _, tc := range commandProfiles {
		m := newMenuForOS(tc.hostname, tc.osID)
		seen := map[string]string{}
		for _, command := range m.directCommands() {
			if previous, ok := seen[command.name]; ok {
				t.Fatalf("%s/%s: %q repetido em %s e %s", tc.hostname, tc.osID, command.name, previous, command.item.action)
			}
			seen[command.name] = command.item.action
			if commandVerbs[strings.Fields(command.name)[0]] || isCommandHelp(command.name) {
				t.Fatalf("%s/%s: %q conflita com um verbo ou com a ajuda", tc.hostname, tc.osID, command.name)
			}
			if !m.profile.supportsMenuAction(tc.osID, command.item.action) {
				t.Fatalf("%s/%s: %q fora do menu", tc.hostname, tc.osID, command.name)
			}
			if consoleActionForArgs(actionArgs(m.profile.menuAction(command.item.action))) == nil {
				t.Fatalf("%s/%s: %q sem handler", tc.hostname, tc.osID, command.name)
			}
		}
		if len(seen) == 0 {
			t.Fatalf("%s/%s sem comandos", tc.hostname, tc.osID)
		}
	}
}

func TestDirectCommandNames(t *testing.T) {
	homeprod := newMenuForOS("homeprod", "arch")
	names := map[string]string{}
	for _, command := range homeprod.directCommands() {
		names[command.name] = command.item.action
	}
	for name, action := range map[string]string{
		"pi": "setup-pi-agent", "git": "setup-git", "mise": "setup-mise", "docker": "setup-docker",
		"login gh": "mise-login-gh", "packages": "homeprod-packages", "user": "homeprod-user",
		"ssh": "configure", "firewall": "firewall", "kuma": "setup-kuma",
	} {
		if names[name] != action {
			t.Fatalf("dotfiles %s deveria rodar %s: %v", name, action, names)
		}
	}
}

func TestDirectCommandArgs(t *testing.T) {
	laptop := newMenuForOS("laptop", "omarchy")
	for _, args := range [][]string{nil, {"--setup-git"}, {"--packages", "install-firefox"}} {
		if directCommandAction(laptop, args) != nil {
			t.Fatalf("%v deveria seguir para o menu ou para as opções internas", args)
		}
	}
	for args, want := range map[string]string{
		"niri": `o comando "niri" não está disponível neste dispositivo`,
		"nada": `comando desconhecido: "nada"`,
	} {
		run := directCommandAction(laptop, strings.Fields(args))
		if run == nil {
			t.Fatalf("%s não virou comando", args)
		}
		var out bytes.Buffer
		err := run(&out, sshConsole{})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: %v", args, err)
		}
	}
}

func TestDirectCommandHelp(t *testing.T) {
	for _, args := range [][]string{{"list"}, {"help"}, {"--help"}, {"login"}} {
		var out bytes.Buffer
		if err := directCommandAction(newMenuForOS("homeprod", "arch"), args)(&out, sshConsole{}); err != nil {
			t.Fatal(err)
		}
		text := out.String()
		if !strings.Contains(text, "login gh") || args[0] == "login" && strings.Contains(text, "  pi ") {
			t.Fatalf("ajuda de %v:\n%s", args, text)
		}
		if args[0] != "login" && !strings.Contains(text, "Agentes de IA → Pi Agent\n  pi ") {
			t.Fatalf("pi ausente na ajuda:\n%s", text)
		}
	}
}
