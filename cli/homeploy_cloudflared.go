package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The connector stays outside Dokploy so that reaching the panel never depends
// on a deploy made by the panel itself. Databases and other services are
// created in the Dokploy panel, not by this CLI.

//go:embed assets/homeploy/cloudflared.yaml
var homePloyCloudflaredCompose string

func setupHomePloyCloudflared(c *sshConsole) error {
	config, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(config) {
		return errors.New("não foi possível localizar a configuração do usuário")
	}
	fmt.Fprintln(c.output, "Crie antes as aplicações e políticas no Cloudflare Access. Configure o túnel remoto para encaminhar apenas os domínios desejados.")
	if err := c.confirm("Subir ou atualizar o conector Cloudflare fora do Dokploy?"); err != nil {
		return err
	}
	unlock, err := lockOperation("homeploy-docker", "Cloudflare Tunnel do HomePloy")
	if err != nil {
		return err
	}
	defer unlock()
	return configureHomePloyCloudflared(c, filepath.Join(config, "dotfiles", "homeploy", "cloudflared"), c.readTunnelToken)
}

func configureHomePloyCloudflared(c *sshConsole, dir string, readToken func() ([]byte, error)) error {
	docker := homePloyDocker()
	state, err := c.commands.capture("", append(docker, "info", "--format", "{{.Swarm.LocalNodeState}} {{.Swarm.ControlAvailable}}")...)
	if err != nil || strings.TrimSpace(state) != "active true" {
		return errors.New("configure o Docker local e instale o Dokploy antes de subir o conector (Swarm manager obrigatório)")
	}
	if _, err := c.commands.capture("", append(docker, "network", "inspect", "dokploy-network", "--format", "{{.Name}}")...); err != nil {
		return errors.New("rede do Dokploy ausente; confirme a instalação antes de prosseguir")
	}
	if err := privateBackupDirectory(dir); err != nil {
		return err
	}
	if err := ensureTunnelToken(dir, "", readToken); err != nil {
		return err
	}
	return startComposeProject(c, docker, dir, "homeploy-cloudflared", homePloyCloudflaredCompose)
}
