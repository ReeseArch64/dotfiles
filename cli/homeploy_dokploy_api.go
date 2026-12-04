package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const homePloyDokployProject = "HomePloy Infrastructure"

// Node is already present in the Dokploy image. This transport works after
// disabling the host's :3000 and never sends the key as a process argument.
const localDokployRequest = `
(async () => {
  const {key, endpoint, body} = JSON.parse(require('node:fs').readFileSync(0, 'utf8'));
  const response = await fetch('http://127.0.0.1:3000/api/' + endpoint, {
    method: body === undefined ? 'GET' : 'POST',
    headers: {'x-api-key': key, 'content-type': 'application/json'},
    body: body === undefined ? undefined : JSON.stringify(body),
    redirect: 'error', signal: AbortSignal.timeout(15000)
  });
  process.stdout.write(JSON.stringify({status: response.status, result: response.ok ? await response.json() : null}));
})().catch(() => { process.exitCode = 1; });`

type dokployRequest func(endpoint string, body, result any) error

type dokployComposeRef struct {
	ID         string `json:"composeId"`
	Name       string `json:"name"`
	SourceType string `json:"sourceType"`
}

type dokployEnvironment struct {
	ID        string              `json:"environmentId"`
	IsDefault bool                `json:"isDefault"`
	Compose   []dokployComposeRef `json:"compose"`
}

func registerHomePloyService(c *sshConsole, service homePloyService, template string, credentials []byte) error {
	docker := homePloyDocker()
	result, err := c.commands.capture("", append(docker, "ps", "--quiet", "--no-trunc", "--filter", "label=com.docker.swarm.service.name=dokploy")...)
	containers := strings.Fields(result)
	if err != nil || len(containers) != 1 || len(containers[0]) != 64 || strings.Trim(containers[0], "0123456789abcdef") != "" {
		return errors.New("precisa haver exatamente um contêiner local do serviço Dokploy em execução")
	}
	fmt.Fprintln(c.output, "No Dokploy, gere uma API key em Settings → API Keys. A chave é usada para esta ação e não é salva pela CLI.")
	secret, err := c.readHidden("API key do Dokploy (entrada oculta): ")
	defer clear(secret)
	if err != nil {
		return err
	}
	key := bytes.TrimSpace(secret)
	if len(key) == 0 {
		return errors.New("API key do Dokploy vazia")
	}
	request := localDokployClient(c.commands, containers[0], key)
	created, err := ensureDokployCompose(request, service, template, credentials)
	if err != nil {
		return err
	}
	if created {
		fmt.Fprintln(c.output, service.title, "cadastrado no projeto", homePloyDokployProject+". Revise o serviço e clique em Deploy no Dokploy.")
	} else {
		fmt.Fprintln(c.output, service.title, "já está no Dokploy. Nenhum ajuste existente foi sobrescrito; gerencie o deploy pelo painel.")
	}
	return nil
}

func localDokployClient(commands sshCommands, container string, key []byte) dokployRequest {
	return func(endpoint string, body, result any) error {
		input, err := json.Marshal(struct {
			Key      string `json:"key"`
			Endpoint string `json:"endpoint"`
			Body     any    `json:"body,omitempty"`
		}{string(key), endpoint, body})
		if err != nil {
			return err
		}
		defer clear(input)
		output, err := commands.capture(string(input), append(homePloyDocker(), "exec", "-i", container, "node", "-e", localDokployRequest)...)
		if err != nil {
			return fmt.Errorf("API local do Dokploy não respondeu a %s", endpoint)
		}
		var response struct {
			Status int             `json:"status"`
			Result json.RawMessage `json:"result"`
		}
		if json.Unmarshal([]byte(output), &response) != nil || response.Status == 0 {
			return fmt.Errorf("resposta inválida da API do Dokploy em %s", endpoint)
		}
		if response.Status < 200 || response.Status >= 300 {
			return fmt.Errorf("API do Dokploy: %s retornou HTTP %d", endpoint, response.Status)
		}
		if result != nil && json.Unmarshal(response.Result, result) != nil {
			return fmt.Errorf("dados inesperados da API do Dokploy em %s", endpoint)
		}
		return nil
	}
}

func ensureDokployCompose(request dokployRequest, service homePloyService, template string, credentials []byte) (bool, error) {
	var projects []struct {
		Name         string               `json:"name"`
		Environments []dokployEnvironment `json:"environments"`
	}
	if err := request("project.all", nil, &projects); err != nil {
		return false, err
	}
	var env dokployEnvironment
	var projectsFound int
	for _, project := range projects {
		if project.Name != homePloyDokployProject {
			continue
		}
		projectsFound++
		for _, candidate := range project.Environments {
			if candidate.IsDefault {
				env = candidate
			}
		}
	}
	switch {
	case projectsFound > 1:
		return false, errors.New("há mais de um projeto com o nome HomePloy Infrastructure; corrija no Dokploy")
	case projectsFound == 0:
		var created struct {
			Environment dokployEnvironment `json:"environment"`
		}
		if err := request("project.create", map[string]string{"name": homePloyDokployProject, "description": "Serviços privados compartilhados do HomePloy"}, &created); err != nil {
			return false, err
		}
		env = created.Environment
	}
	if env.ID == "" {
		return false, errors.New("ambiente padrão do projeto HomePloy Infrastructure não encontrado")
	}
	for _, compose := range env.Compose {
		if compose.Name == service.title {
			return false, nil
		}
	}
	var compose dokployComposeRef
	body := map[string]string{
		"name": service.title, "appName": "homeploy-infra-" + service.id,
		"environmentId": env.ID, "composeType": "docker-compose", "sourceType": "raw", "composeFile": template,
	}
	if err := request("compose.create", body, &compose); err != nil {
		return false, err
	}
	if compose.ID == "" || compose.SourceType != "raw" {
		return false, errors.New("cadastro incompleto; confira a origem Raw e o Compose no Dokploy antes de fazer deploy")
	}
	if len(credentials) != 0 {
		if err := request("compose.saveEnvironment", map[string]any{"composeId": compose.ID, "env": string(credentials), "createEnvFile": true}, nil); err != nil {
			return false, fmt.Errorf("serviço cadastrado, mas as variáveis não foram salvas; restaure-as na aba Environment antes de fazer deploy: %w", err)
		}
	}
	return true, nil
}
