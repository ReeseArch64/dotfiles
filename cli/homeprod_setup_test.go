package main

import (
	"errors"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestHomeProdSetupMenuOnlyOnArch(t *testing.T) {
	for _, tt := range []struct {
		host, osID string
		enabled    bool
	}{
		{"homeprod", "arch", true}, {"homeprod", "ubuntu", false}, {"homeprod", "cachyos", false},
		{"homelab", "arch", false}, {"desktop", "arch", false},
	} {
		m := newMenuForOS(tt.host, tt.osID)
		m.screen = screenServer
		if _, found := findMenuLink(m, screenVPSSetup); found != tt.enabled {
			t.Fatalf("%s/%s: item de preparação incorreto: %v", tt.host, tt.osID, m.items())
		}
		if tt.enabled {
			m = openMenu(t, m, screenVPSSetup)
			for i, action := range []string{"packages", "user"} {
				it := m.items()[i]
				args := actionArgs(m.profile.menuAction(it.action))
				if it.disabled || !slices.Equal(args, []string{"--homeprod", action}) || consoleActionForArgs(args) == nil {
					t.Fatalf("ação %q, args %v", action, args)
				}
			}
		}
	}
}

func TestHomeProdBasePackagesUseFullUpgrade(t *testing.T) {
	for _, root := range []bool{true, false} {
		var args []string
		c := sshConsole{output: io.Discard, ask: func(_ promptKind, _ string) (string, error) { return "", nil },
			commands: sshCommands{interactive: func(argv ...string) error { args = argv; return nil }}}
		if err := installHomeProdBase(&c, root); err != nil {
			t.Fatal(err)
		}
		want := []string{"pacman", "-Syu", "--needed", "--", "base-devel", "curl", "wget", "git", "sudo",
			"nss", "nspr", "at-spi2-core", "libcups", "libxkbcommon", "alsa-lib",
			"libxcomposite", "libxdamage", "libxfixes", "libxrandr", "libxtst",
			"ttf-liberation", "noto-fonts", "noto-fonts-emoji"}
		if !root {
			want = slices.Insert(want, 0, "sudo", "--")
		}
		if !slices.Equal(args, want) {
			t.Fatalf("comando = %v; esperado %v", args, want)
		}
	}
}

func TestHomeProdUserPasswordAndSudoers(t *testing.T) {
	for _, scenario := range []string{"novo", "existente", "passwd cancelado", "sudoers não incluído", "sudoers conflitante"} {
		t.Run(scenario, func(t *testing.T) {
			directory := t.TempDir()
			target := filepath.Join(directory, "90-dotfiles-alsgy")
			if scenario == "sudoers conflitante" {
				if err := os.WriteFile(target, []byte("# regra manual\n"), 0440); err != nil {
					t.Fatal(err)
				}
			}
			var interactive []string
			commands := sshCommands{
				capture: func(input string, args ...string) (string, error) {
					if input != "" {
						t.Fatalf("entrada inesperada para %s", args[0])
					}
					if args[0] == "visudo" && len(args) == 4 {
						sdkTestContent(t, args[3], homeProdSudoRule)
					}
					// sudo-rs lists only the main file, even with the rule included.
					if args[0] == "visudo" && len(args) == 2 {
						return "/etc/sudoers: parsed OK\n", nil
					}
					if args[0] == "sudo" && scenario == "sudoers não incluído" {
						return "", errors.New("exit status 1")
					}
					return "", nil
				},
				interactive: func(args ...string) error {
					interactive = append(interactive, strings.Join(args, " "))
					if args[0] == "passwd" && scenario == "passwd cancelado" {
						return errors.New("interrompido")
					}
					return nil
				},
			}
			c := sshConsole{commands: commands, output: io.Discard}
			lookup := func(name string) (*user.User, error) {
				if scenario == "existente" {
					return &user.User{Username: name, Uid: "1000"}, nil
				}
				return nil, user.UnknownUserError(name)
			}
			err := setupHomeProdUser(&c, "arch", directory, lookup)
			success := scenario == "novo" || scenario == "existente"
			if (err == nil) != success {
				t.Fatalf("resultado inesperado: %v", err)
			}
			want := []string{"useradd --create-home --user-group --home-dir /home/alsgy --shell /bin/bash -- alsgy", "passwd -- alsgy"}
			switch scenario {
			case "existente":
				want = want[1:]
			case "sudoers conflitante":
				want = nil
			}
			if !slices.Equal(interactive, want) || jobCanCapture([]string{"passwd", "--", "alsgy"}) {
				t.Fatalf("comandos do terminal: %v", interactive)
			}
			switch {
			case success:
				sdkTestContent(t, target, homeProdSudoRule)
				info, err := os.Stat(target)
				if err != nil || info.Mode().Perm() != 0440 {
					t.Fatalf("permissões incorretas: %v, %v", info, err)
				}
			case scenario == "sudoers conflitante":
				sdkTestContent(t, target, "# regra manual\n")
			default:
				if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("regra permaneceu após falha: %v", err)
				}
			}
		})
	}
}
