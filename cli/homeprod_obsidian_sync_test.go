package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestHomeProdObsidianSyncRoute(t *testing.T) {
	const action = "setup-obsidian-sync"
	p := identifyProfile("homeprod-alan")
	args := actionArgs(p.menuAction(action))
	if !slices.Equal(args, []string{"--homeprod", action}) || consoleActionForArgs(args) == nil {
		t.Fatalf("rota inválida: %v", args)
	}
	for _, tc := range [][2]string{{"homeprod", "ubuntu"}, {"homelab", "ubuntu"}, {"desktop", "arch"}, {"homeploy", "ubuntu"}} {
		if identifyProfile(tc[0]).supportsMenuAction(tc[1], action) {
			t.Errorf("Obsidian Sync não deveria aparecer em %v", tc)
		}
	}
}

func TestConfigureHomeProdObsidianSync(t *testing.T) {
	for _, tc := range []struct {
		rebuildSQLite          bool
		name                   string
		newVault, brokenSQLite bool
		badVaultList, denySudo bool
		wantError              string
	}{
		{name: "reutiliza cliente e vínculo existentes"},
		{name: "reinstala cliente sem bindings e vincula vault", newVault: true, brokenSQLite: true},
		{name: "recompila binding após instalação sem efeito", brokenSQLite: true, rebuildSQLite: true},
		{name: "recusa modificar vínculo se não pode listar", badVaultList: true, wantError: "verificar os vaults locais"},
		{name: "reporta serviço iniciado sem linger", denySudo: true, wantError: "pode parar ao sair do SSH"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			vault := filepath.Join(home, obsidianSyncVault)
			config := filepath.Join(home, ".config")
			ob := filepath.Join(home, obsidianSyncBinary)
			installed := !tc.brokenSQLite
			linger := !tc.newVault && !tc.denySudo
			var calls []string
			c := sshConsole{home: home, output: io.Discard, ask: func(kind promptKind, label string) (string, error) {
				if !tc.newVault || kind != promptText {
					t.Fatalf("prompt inesperado: %v %s", kind, label)
				}
				return "Cowork", nil
			}}
			c.commands = sshCommands{
				capture: func(input string, args ...string) (string, error) {
					if input != "" {
						t.Fatal("stdin inesperado")
					}
					if args[0] == "/usr/bin/mise" {
						switch args[6] {
						case "node":
							calls = append(calls, "sqlite")
							if !installed {
								return "", errors.New("binding ausente")
							}
							return "", nil
						case ob:
							calls = append(calls, args[7])
							switch args[7] {
							case "--version":
								return obsidianSyncVersion + "\n", nil
							case "sync-list-local":
								switch {
								case tc.badVaultList:
									return "{}", nil
								case tc.newVault:
									return `{"vaults":[]}`, nil
								default:
									return `{"vaults":[{"path":` + quotedObsidianPath(t, vault) + `}]}`, nil
								}
							case "sync-list-remote":
								return "Cowork", nil
							case "sync-status":
								return `{"vaultPath":` + quotedObsidianPath(t, vault) + `}`, nil
							}
						}
					}
					switch args[0] {
					case "systemd-analyze":
						calls = append(calls, "verify")
					case "systemctl":
						calls = append(calls, strings.Join(args[2:], " "))
					case "pacman":
					case "loginctl":
						if linger {
							return "yes\n", nil
						}
						return "no\n", nil
					case "/usr/bin/loginctl":
						return "", errors.New("access denied")
					default:
						t.Fatalf("comando inesperado: %v", args)
					}
					return "", nil
				},
				interactive: func(args ...string) error {
					switch {
					case slices.Equal(args, []string{"/usr/bin/mise", "--cd", "/", "install", obsidianSyncNode}):
						calls = append(calls, "node-install")
					case len(args) > 7 && args[6] == "npm" && args[7] == "rebuild":
						want := []string{"npm", "rebuild", "--prefix", filepath.Join(home, obsidianSyncPrefix), "--ignore-scripts=false", "better-sqlite3"}
						if !slices.Equal(args[6:], want) {
							t.Fatalf("npm rebuild: %v", args)
						}
						installed = true
						calls = append(calls, "npm-rebuild")
					case len(args) > 7 && args[6] == "npm":
						want := []string{"npm", "install", "--prefix", filepath.Join(home, obsidianSyncPrefix), "--ignore-scripts=false", "--no-audit", "--no-fund", "obsidian-headless@" + obsidianSyncVersion}
						if !slices.Equal(args[6:], want) {
							t.Fatalf("npm: %v", args)
						}
						installed = !tc.rebuildSQLite
						calls = append(calls, "npm-install")
					case len(args) > 7 && args[6] == ob && args[7] == "login":
						calls = append(calls, "login")
					case len(args) > 7 && args[6] == ob && args[7] == "sync-setup":
						if !slices.Equal(args[8:], []string{"--vault=Cowork", "--path", vault}) {
							t.Fatalf("sync-setup: %v", args)
						}
						calls = append(calls, "sync-setup")
					case slices.Equal(args, []string{"sudo", "--", "/usr/bin/loginctl", "enable-linger", "--", "alsgy"}):
						calls = append(calls, "sudo-linger")
						if tc.denySudo {
							return errors.New("sudo cancelado")
						}
						linger = true
					default:
						t.Fatalf("comando interativo inesperado: %v", args)
					}
					return nil
				},
			}
			err := configureHomeProdObsidianSync(&c, "/usr/bin/mise", "alsgy", config)
			if tc.wantError == "" && err != nil || tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError)) {
				t.Fatalf("resultado: %v; erro esperado: %q", err, tc.wantError)
			}
			want := []string{"node-install", "--version", "sqlite"}
			if tc.brokenSQLite {
				want = append(want, "npm-install", "--version", "sqlite")
			}
			if tc.rebuildSQLite {
				want = append(want, "npm-rebuild", "--version", "sqlite")
			}
			want = append(want, "sync-list-local")
			if tc.newVault {
				want = append(want, "login", "sync-list-remote", "sync-setup", "sync-status")
			}
			unit := filepath.Join(config, "systemd", "user", obsidianSyncService)
			if tc.badVaultList {
				if _, err := os.Stat(unit); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("unidade instalada sem confirmação de vínculo: %v", err)
				}
			} else {
				want = append(want, "verify", "daemon-reload", "enable --now "+obsidianSyncService, "is-active --quiet "+obsidianSyncService)
				if tc.newVault || tc.denySudo {
					want = append(want, "sudo-linger")
				}
				body, err := os.ReadFile(unit)
				if err != nil || !strings.Contains(string(body), "sync --continuous --path %h/vaults/obsidian") ||
					!strings.Contains(string(body), "Restart=always") || !strings.Contains(string(body), "WantedBy=default.target") {
					t.Fatalf("unidade inválida: %s, %v", body, err)
				}
			}
			if !slices.Equal(calls, want) {
				t.Fatalf("comandos: %v; esperados %v", calls, want)
			}
		})
	}
}

func TestHomeProdObsidianSyncPreservesManualUnit(t *testing.T) {
	dir := t.TempDir()
	unit := filepath.Join(dir, "systemd", "user", obsidianSyncService)
	if err := os.MkdirAll(filepath.Dir(unit), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(unit, []byte("# configuração manual\n"), 0600); err != nil {
		t.Fatal(err)
	}
	c := sshConsole{home: dir}
	if err := configureHomeProdObsidianSync(&c, "/usr/bin/mise", "alsgy", dir); err == nil || !strings.Contains(err.Error(), "não foi sobrescrita") {
		t.Fatalf("unidade manual aceita: %v", err)
	}
	sdkTestContent(t, unit, "# configuração manual\n")
}

func quotedObsidianPath(t *testing.T, path string) string {
	t.Helper()
	data, err := json.Marshal(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
