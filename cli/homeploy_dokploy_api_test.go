package main

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestEnsureDokployComposeUsesDefaultEnvironmentAndDoesNotDeploy(t *testing.T) {
	service, _ := homePloyServiceNamed("postgresql")
	for _, tt := range []struct {
		name      string
		projects  string
		saveError bool
		want      []string
	}{
		{"criar projeto", `[]`, false, []string{"project.all", "project.create", "compose.create", "compose.saveEnvironment"}},
		{"usar ambiente padrão", `[{"name":"HomePloy Infrastructure","environments":[{"environmentId":"preview"},{"environmentId":"initial","isDefault":true}]}]`, false, []string{"project.all", "compose.create", "compose.saveEnvironment"}},
		{"não alterar cadastro existente", `[{"name":"HomePloy Infrastructure","environments":[{"environmentId":"initial","isDefault":true,"compose":[{"composeId":"existing","name":"PostgreSQL"}]}]}]`, false, []string{"project.all"}},
		{"falha ao gravar credenciais impede instalação completa", `[]`, true, []string{"project.all", "project.create", "compose.create", "compose.saveEnvironment"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			const template = "services:\n  postgresql:\n    image: postgres\n"
			const secret = "POSTGRES_PASSWORD=fixture\n"
			var calls []string
			request := func(endpoint string, body, result any) error {
				calls = append(calls, endpoint)
				switch endpoint {
				case "project.all":
					return json.Unmarshal([]byte(tt.projects), result)
				case "project.create":
					return json.Unmarshal([]byte(`{"environment":{"environmentId":"initial"}}`), result)
				case "compose.create":
					v := body.(map[string]string)
					if v["environmentId"] != "initial" || v["sourceType"] != "raw" || v["appName"] != "homeploy-infra-postgresql" || v["composeFile"] != template || v["serverId"] != "" {
						t.Fatalf("configuração do serviço incorreta: %v", v)
					}
					return json.Unmarshal([]byte(`{"composeId":"registered","sourceType":"raw"}`), result)
				case "compose.saveEnvironment":
					v := body.(map[string]any)
					if v["composeId"] != "registered" || v["env"] != secret || v["createEnvFile"] != true {
						t.Fatal("não enviou credenciais via Environment")
					}
					if tt.saveError {
						return errors.New("falha simulada")
					}
					return nil
				default:
					t.Fatalf("operação inesperada: %s", endpoint)
					return nil
				}
			}
			created, err := ensureDokployCompose(request, service, template, []byte(secret))
			if created != (len(tt.want) > 1 && !tt.saveError) || (err != nil) != tt.saveError || !slices.Equal(calls, tt.want) {
				t.Fatalf("criado=%t, erro=%v, operações=%v", created, err, calls)
			}
			if err != nil && (!strings.Contains(err.Error(), "variáveis não foram salvas") || strings.Contains(err.Error(), secret)) {
				t.Fatalf("erro inseguro ou inesperado: %v", err)
			}
		})
	}
}

func TestLocalDokployClientKeepsSecretsOffCommandLineAndErrors(t *testing.T) {
	const key = "api-key-fixture"
	const secret = "password-fixture"
	commands := sshCommands{capture: func(input string, args ...string) (string, error) {
		prefix := append(homePloyDocker(), "exec", "-i", "dokploy-container", "node", "-e")
		if len(args) != len(prefix)+1 || !slices.Equal(args[:len(prefix)], prefix) || strings.Contains(strings.Join(args, " "), key) || strings.Contains(strings.Join(args, " "), secret) {
			t.Fatal("credencial enviada nos argumentos ou destino incorreto")
		}
		var payload struct {
			Key      string            `json:"key"`
			Endpoint string            `json:"endpoint"`
			Body     map[string]string `json:"body"`
		}
		if json.Unmarshal([]byte(input), &payload) != nil || payload.Key != key || payload.Endpoint != "compose.saveEnvironment" || payload.Body["env"] != secret {
			t.Fatal("requisição local inválida")
		}
		return "", errors.New(key + secret)
	}}
	client := localDokployClient(commands, "dokploy-container", []byte(key))
	if err := client("compose.saveEnvironment", map[string]string{"env": secret}, nil); err == nil || strings.Contains(err.Error(), key) || strings.Contains(err.Error(), secret) {
		t.Fatal("erro do cliente deixou escapar credenciais")
	}
}

func TestHomePloyRefusesDuplicateStandaloneCompose(t *testing.T) {
	commands := sshCommands{capture: func(_ string, args ...string) (string, error) {
		if !slices.Contains(args, "label=com.docker.compose.project=homeploy-postgresql") {
			t.Fatalf("filtro de projeto incorreto: %v", args)
		}
		return "container-existente", nil
	}}
	if err := checkHomePloyStandalone(commands, "postgresql"); err == nil || !strings.Contains(err.Error(), "sem apagar o volume") {
		t.Fatalf("projeto existente não bloqueou importação: %v", err)
	}
}
