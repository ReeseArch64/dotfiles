package main

import (
	"errors"
	"io"
	"path/filepath"
	"slices"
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
	for _, scenario := range []string{"preparado", "sem arquivo", "sem loopback", "listener tcp", "drop-in", "unidade substituída", "configuração inválida", "ativação falhou", "grupo falhou"} {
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
			var started, validated, added bool
			commands := sshCommands{
				capture: func(_ string, args ...string) (string, error) {
					if slices.Equal(args, []string{"dockerd", "--validate", "--config-file", path}) {
						validated = true
						if scenario == "configuração inválida" {
							return "", errors.New("erro de validação")
						}
						return "", nil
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
					switch {
					case validated && slices.Equal(args, []string{"systemctl", "enable", "--now", dockerService}):
						if scenario == "ativação falhou" {
							return errors.New("erro no systemctl")
						}
						started = true
					case started && slices.Equal(args, []string{"usermod", "-aG", "docker", "--", "alsgy"}):
						if scenario == "grupo falhou" {
							return errors.New("erro no usermod")
						}
						added = true
					default:
						t.Fatalf("comando inesperado: %v", args)
					}
					return nil
				},
			}
			err := enableHomeProdDocker(path, "alsgy", commands, io.Discard)
			want := scenario == "preparado"
			if (err == nil) != want || added != want || started != (want || scenario == "grupo falhou") {
				t.Fatalf("serviço iniciado=%t, usuário no grupo=%t, erro=%v", started, added, err)
			}
		})
	}
}
