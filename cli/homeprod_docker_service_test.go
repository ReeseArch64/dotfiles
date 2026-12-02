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

func TestHomeProdDockerStartRequiresConfirmation(t *testing.T) {
	c := sshConsole{output: io.Discard, ask: func(_ promptKind, _ string) (string, error) {
		return "", errActionCanceled
	}}
	if err := confirmHomeProdDockerStart(&c); !errors.Is(err, errActionCanceled) {
		t.Fatalf("cancelamento não respeitado: %v", err)
	}
}

func TestEnableHomeProdDockerChecksConfigAndUnits(t *testing.T) {
	for _, scenario := range []string{"preparado", "sem arquivo", "sem loopback", "listener tcp", "drop-in", "unidade substituída", "configuração inválida", "ativação falhou", "grupo falhou", "kernel sem módulos", "ativo sem módulos", "criação do grupo falhou"} {
		t.Run(scenario, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "daemon.json")
			if scenario != "sem arquivo" {
				config := `{"ip":"127.0.0.1","default-network-opts":{"bridge":{"com.docker.network.bridge.host_binding_ipv4":"127.0.0.1"}}}`
				switch scenario {
				case "sem loopback":
					config = `{}`
				case "listener tcp":
					config = `{"hosts":["tcp://0.0.0.0:2375"]}`
				}
				sdkTestFile(t, path, config)
			}
			modulesDir := t.TempDir()
			const kernel = "7.3.6-arch1-2"
			if scenario != "kernel sem módulos" && scenario != "ativo sem módulos" {
				if err := os.Mkdir(filepath.Join(modulesDir, kernel), 0755); err != nil {
					t.Fatal(err)
				}
			}
			var started, validated, groupReady, added bool
			var output bytes.Buffer
			commands := sshCommands{
				capture: func(_ string, args ...string) (string, error) {
					if slices.Equal(args, []string{"dockerd", "--validate", "--config-file", path}) {
						validated = true
						if scenario == "configuração inválida" {
							return "", errors.New("erro de validação")
						}
						return "", nil
					}
					switch {
					case slices.Equal(args, []string{"systemctl", "is-active", "--quiet", dockerService}):
						if scenario == "ativo sem módulos" {
							return "", nil
						}
						return "", errors.New("inativo")
					case slices.Equal(args, []string{"uname", "-r"}):
						return kernel + "\n", nil
					case slices.Equal(args, []string{"groupadd", "--system", "--force", "docker"}):
						if !validated || scenario == "kernel sem módulos" {
							t.Fatal("grupo criado antes da validação")
						}
						if scenario == "criação do grupo falhou" {
							return "", errors.New("erro no groupadd")
						}
						groupReady = true
						return "", nil
					case slices.Equal(args, []string{"systemctl", "enable", "--now", dockerService}):
						if !groupReady {
							t.Fatal("serviço iniciado antes de preparar o grupo do socket")
						}
						if scenario == "ativação falhou" {
							return "", errors.New("erro no systemctl")
						}
						started = true
						return "", nil
					case slices.Equal(args, []string{"journalctl", "-u", dockerService, "-b", "-n", "15", "--no-pager", "-o", "cat"}):
						if scenario != "ativação falhou" {
							t.Fatal("journal consultado fora de uma falha de ativação")
						}
						return "failed to start daemon: erro de teste", nil
					}
					unit := args[len(args)-1]
					if !slices.Equal(args, []string{"systemctl", "show", "--property=FragmentPath,DropInPaths", "--", unit}) ||
						(unit != dockerService && unit != "docker.socket") {
						t.Fatalf("consulta inesperada: %v", args)
					}
					fragment := "/usr/lib/systemd/system/" + unit
					var dropIn string
					if scenario == "unidade substituída" {
						fragment = "/etc/systemd/system/" + unit
					}
					if scenario == "drop-in" && unit == "docker.socket" {
						dropIn = "/etc/systemd/system/docker.socket.d/listen.conf"
					}
					return "FragmentPath=" + fragment + "\nDropInPaths=" + dropIn + "\n", nil
				},
				interactive: func(args ...string) error {
					if !started || !slices.Equal(args, []string{"usermod", "-aG", "docker", "--", "alsgy"}) {
						t.Fatalf("comando inesperado: %v", args)
					}
					if scenario == "grupo falhou" {
						return errors.New("erro no usermod")
					}
					added = true
					return nil
				},
			}
			err := enableHomeProdDocker(path, "alsgy", modulesDir, commands, &output)
			want := scenario == "preparado" || scenario == "ativo sem módulos"
			if scenario == "kernel sem módulos" && (err == nil || !strings.Contains(err.Error(), kernel)) {
				t.Fatalf("erro de kernel ausente: %v", err)
			}
			if scenario == "ativação falhou" && !strings.Contains(output.String(), "failed to start daemon: erro de teste") {
				t.Fatalf("a causa da falha não foi exibida: %s", &output)
			}
			if (err == nil) != want || added != want || started != (want || scenario == "grupo falhou") {
				t.Fatalf("serviço iniciado=%t, usuário no grupo=%t, erro=%v", started, added, err)
			}
		})
	}
}
