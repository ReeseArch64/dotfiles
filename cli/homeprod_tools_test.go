package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestHomeProdToolRoutesOnlyOnArch(t *testing.T) {
	for _, tt := range []struct {
		page screen
		want []string
	}{
		{screenSystem, []string{"Fish", "Fastfetch", "Servidor"}},
		{screenPrograms, []string{"Ferramentas de Terminal"}},
		{screenProgramming, []string{"Git", "Mise", "Docker", "Login das CLIs"}},
	} {
		for _, osID := range []string{"arch", "ubuntu", "cachyos"} {
			m := newMenuForOS("homeprod-alan", osID)
			m.screen = tt.page
			var enabled []string
			for _, it := range m.items() {
				if !it.disabled {
					enabled = append(enabled, it.title)
				}
			}
			want := tt.want
			if osID != "arch" {
				want = nil
				if osID == "ubuntu" && tt.page == screenSystem {
					want = []string{"Servidor"}
				}
			}
			if !slices.Equal(enabled, want) {
				t.Fatalf("%s em %s: %v, esperado %v", screenTitles[tt.page], osID, enabled, want)
			}
		}
	}
	for _, tt := range []struct {
		page screen
		args []string
	}{
		{screenTerminalTools, []string{"--homeprod", "terminal-tools"}},
		{screenFish, []string{"--homeprod", "setup-fish"}},
		{screenFastfetch, []string{"--homeprod", "setup-fastfetch"}},
		{screenGit, []string{"--setup-git"}},
		{screenMise, []string{"--setup-mise"}},
	} {
		m := newMenuForOS("homeprod-alan", "arch")
		m.screen = tt.page
		var found [][]string
		for _, it := range m.items() {
			if !it.disabled {
				found = append(found, actionArgs(m.profile.menuAction(it.action)))
			}
		}
		if len(found) != 1 || !slices.Equal(found[0], tt.args) || consoleActionForArgs(found[0]) == nil {
			t.Fatalf("rotas de %s: %v", screenTitles[tt.page], found)
		}
	}
}

func TestHomeProdFastfetchRendersFaceWithoutTerminalPixels(t *testing.T) {
	for _, tool := range []string{"fastfetch", "chafa", "fish"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s necessário para testar a renderização", tool)
		}
	}
	home := t.TempDir()
	config := filepath.Join(home, "custom-config")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", config)
	t.Setenv("TERM", "xterm-256color")
	for src, dst := range map[string]string{
		"arch/homeprod/fastfetch/config.jsonc": filepath.Join(config, "fastfetch", "config.jsonc"),
		"arch/homeprod/fish/config.fish":       filepath.Join(config, "fish", "config.fish"),
		"cachyos/fastfetch/face.jpg":           filepath.Join(home, ".face"),
	} {
		data, err := os.ReadFile(filepath.Join("..", src))
		if err != nil {
			t.Fatal(err)
		}
		sdkTestFile(t, dst, string(data))
	}
	for _, args := range [][]string{{"fastfetch", "--show-errors", "--structure", "os"}, {"fish", "-i", "-c", "fish_greeting"}} {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		out, err := exec.CommandContext(ctx, args[0], args[1:]...).CombinedOutput()
		cancel()
		if err != nil || !strings.ContainsAny(string(out), "▀▄█▌▐▖▗▘▝") {
			t.Fatalf("%v não renderizou ~/.face sem terminal: %v\n%s", args, err, out)
		}
	}
}

func TestHomeProdIdentityDoesNotChangeAuthorizedKeys(t *testing.T) {
	if _, err := exec.LookPath("ssh-keygen"); err != nil {
		t.Skip("ssh-keygen necessário")
	}
	home := t.TempDir()
	sshDir, err := sshDirectory(home)
	if err != nil {
		t.Fatal(err)
	}
	authorized := filepath.Join(sshDir, "authorized_keys")
	sdkTestFile(t, authorized, "# entrada preservada\n")
	calls, agent := 0, 0
	location := backupLocation{path: filepath.Join(t.TempDir(), "backups")}
	c := sshConsole{home: home, output: io.Discard, commands: sshCommands{
		capture: func(input string, args ...string) (string, error) {
			switch {
			case args[0] == "ssh-keygen" && args[1] == "-lf":
				cmd := exec.Command(args[0], args[1:]...)
				cmd.Stdin = strings.NewReader(input)
				out, err := cmd.CombinedOutput()
				return string(out), err
			case slices.Equal(args, []string{"pacman", "-Q", "openssh"}):
				return "openssh instalado", nil
			case args[0] == "ssh" && args[1] == "-G":
				out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
				return string(out), err
			case args[0] == "systemctl" && args[1] == "--user" && slices.Contains(args, "ssh-agent.socket"):
				agent++
				return "", nil
			}
			t.Fatalf("comando inesperado: %v", args)
			return "", nil
		},
		interactive: func(args ...string) error {
			calls++
			if args[0] != "ssh-keygen" || !slices.Contains(args, "ed25519") {
				t.Fatalf("geração inesperada: %v", args)
			}
			return exec.Command(args[0], append(args[1:], "-N", "")...).Run()
		},
	}}
	if err := configureHomeProdIdentity(&c, location); err != nil {
		t.Fatal(err)
	}
	key := filepath.Join(sshDir, "id_homeprod")
	info, err := os.Stat(key)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("permissões da chave privada: %v, %v", info, err)
	}
	public, err := os.ReadFile(key + ".pub")
	if err != nil || !strings.HasPrefix(string(public), "ssh-ed25519 ") {
		t.Fatalf("chave Ed25519 não foi criada: %v", err)
	}
	sdkTestContent(t, filepath.Join(sshDir, "config"), clientSSHConfig("id_homeprod"))
	if err := configureHomeProdIdentity(&c, location); err != nil || calls != 1 || agent == 0 {
		t.Fatalf("a chave existente deveria ser reaproveitada: %v, %d gerações, agente %d", err, calls, agent)
	}
	sdkTestContent(t, key+".pub", string(public))
	sdkTestContent(t, authorized, "# entrada preservada\n")
}

func TestApplyHomeProdDockerDoesNotRewriteAnUnsafeRunningDaemon(t *testing.T) {
	for _, scenario := range []string{"ok", "ativo", "habilitado", "validação falhou"} {
		t.Run(scenario, func(t *testing.T) {
			const original = `{"log-level":"warn","default-network-opts":{"bridge":{"com.docker.network.driver.mtu":"1400"}}}`
			dir := t.TempDir()
			target := filepath.Join(dir, "daemon.json")
			sdkTestFile(t, target, original)
			backups := 0
			commands := sshCommands{capture: func(_ string, args ...string) (string, error) {
				switch {
				case len(args) == 5 && args[0] == "systemctl" && args[1] == "show":
					if args[4] == "docker.socket" {
						switch scenario {
						case "ativo":
							return "ActiveState=active\nUnitFileState=disabled", nil
						case "habilitado":
							return "ActiveState=inactive\nUnitFileState=enabled", nil
						}
					}
					return "ActiveState=inactive\nUnitFileState=disabled", nil
				case len(args) == 4 && slices.Equal(args[:3], []string{"dockerd", "--validate", "--config-file"}):
					if scenario == "validação falhou" {
						return "", errors.New("configuração rejeitada")
					}
					return "configuration OK", nil
				default:
					t.Fatalf("comando não permitido: %v", args)
					return "", nil
				}
			}}
			save := func(data []byte) (string, error) {
				backups++
				if string(data) != original {
					t.Fatal("backup não preservou original")
				}
				return "backup", nil
			}
			err := applyHomeProdDocker(dir, commands, io.Discard, save)
			if scenario != "ok" {
				if err == nil || backups != 0 {
					t.Fatalf("mudança indevida após falha: %v, %d", err, backups)
				}
				sdkTestContent(t, target, original)
				return
			}
			if err != nil || backups != 1 {
				t.Fatalf("configuração: %v, backups=%d", err, backups)
			}
			data, err := os.ReadFile(target)
			if err != nil || !strings.Contains(string(data), `"ip": "127.0.0.1"`) ||
				!strings.Contains(string(data), `"com.docker.network.bridge.host_binding_ipv4": "127.0.0.1"`) ||
				!strings.Contains(string(data), `"com.docker.network.driver.mtu": "1400"`) {
				t.Fatalf("configuração inesperada: %s, %v", data, err)
			}
			commands.capture = func(_ string, args ...string) (string, error) {
				t.Fatalf("não deve consultar ou alterar o serviço ao reaplicar arquivo idêntico: %v", args)
				return "", nil
			}
			if err := applyHomeProdDocker(dir, commands, io.Discard, save); err != nil || backups != 1 {
				t.Fatalf("reaplicação não idempotente: %v, backups=%d", err, backups)
			}
		})
	}
	if _, err := homeProdDockerConfig([]byte(`{"hosts":["tcp://0.0.0.0:2375"]}`)); err == nil {
		t.Fatal("listener TCP existente aceito")
	}
}
