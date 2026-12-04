package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	dokployVersion      = "v0.31.8"
	dokployInstallerURL = "https://dokploy.com/install.sh"
	dokployInstallerSHA = "9793e1c3b1d7586064e4e513a092f7c4a6362cf16a6e00503286704fd5672bf1"
)

func homePloyDocker() []string {
	return []string{"env", "-u", "DOCKER_CONTEXT", "docker", "--host", "unix:///var/run/docker.sock"}
}

func configureHomePloyDocker(c *sshConsole, username string) error {
	if err := c.confirm("Instalar Docker e Compose pelo APT, ativar no boot e adicionar seu usuário ao grupo docker (equivalente a root)?"); err != nil {
		return err
	}
	unlock, err := lockOperation("homeploy-docker", "Docker no HomePloy")
	if err != nil {
		return err
	}
	defer unlock()
	docker := homePloyDocker()
	if _, err := c.commands.capture("", append(docker, "--version")...); err != nil {
		if err := c.ensureUbuntuPackages("docker.io", "docker-compose-v2"); err != nil {
			return err
		}
	} else if _, err := c.commands.capture("", append(docker, "compose", "version")...); err != nil {
		// Do not mix Ubuntu's docker.io packages with an existing Docker CE installation.
		if _, err := c.commands.capture("", "dpkg-query", "-s", "docker.io"); err != nil {
			return errors.New("Docker já instalado sem Compose; instale o plugin pela mesma origem do Engine")
		}
		if err := c.ensureUbuntuPackages("docker-compose-v2"); err != nil {
			return err
		}
	}
	if _, err := c.commands.capture("", append(docker, "compose", "version")...); err != nil {
		return fmt.Errorf("verificar Docker Compose: %w", err)
	}
	if err := c.commands.interactive("sudo", "systemctl", "enable", "--now", "docker.service"); err != nil {
		return err
	}
	if err := c.commands.interactive(append([]string{"sudo"}, append(docker, "version", "--format", "{{.Server.Version}}")...)...); err != nil {
		return fmt.Errorf("verificar Engine local: %w", err)
	}
	if err := c.commands.interactive("sudo", "usermod", "-aG", "docker", "--", username); err != nil {
		return err
	}
	fmt.Fprintln(c.output, "Abra uma nova sessão SSH antes de usar as ações Docker sem sudo.")
	return nil
}

func dokployNewHost(commands sshCommands, configDir string) error {
	docker := homePloyDocker()
	state, err := commands.capture("", append(docker, "info", "--format", "{{.Swarm.LocalNodeState}}")...)
	if err != nil {
		return errors.New("Docker local indisponível; configure o Docker e reabra a sessão SSH")
	}
	if status := strings.TrimSpace(state); status != "inactive" {
		return errors.New("Swarm já configurado; não execute o instalador inicial. Use o procedimento de atualização ou restauração do Dokploy")
	}
	containers, err := commands.capture("", append(docker, "ps", "-aq")...)
	if err != nil || strings.TrimSpace(containers) != "" {
		return errors.New("o instalador do Dokploy exige um Docker novo, sem contêineres existentes")
	}
	if _, err := os.Lstat(configDir); !errors.Is(err, os.ErrNotExist) {
		return errors.New("/etc/dokploy já existe; revise o estado e o procedimento de recuperação antes de instalar")
	}
	return nil
}

func configureHomePloyDokploy(c *sshConsole) error {
	unlock, err := lockOperation("homeploy-docker", "Dokploy")
	if err != nil {
		return err
	}
	defer unlock()
	if err := dokployNewHost(c.commands, "/etc/dokploy"); err != nil {
		return err
	}
	fmt.Fprintln(c.output, "O instalador oficial inicializa Docker Swarm e publica 80, 443 e 3000. Portas Docker podem contornar o UFW.")
	if err := c.confirm("Você já bloqueou essas portas e as portas do Swarm no firewall do provedor (IPv4 e IPv6), mantendo acesso SSH para o bootstrap privado?"); err != nil {
		return err
	}
	body, err := downloadDokployInstaller()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "dotfiles-dokploy-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "install.sh")
	if err := os.WriteFile(path, body, 0600); err != nil {
		return err
	}
	if err := dokployNewHost(c.commands, "/etc/dokploy"); err != nil {
		return err
	}
	if err := c.commands.interactive("sudo", "env", "-u", "DOCKER_CONTEXT", "DOCKER_HOST=unix:///var/run/docker.sock", "DOKPLOY_VERSION="+dokployVersion, "/bin/bash", path); err != nil {
		return fmt.Errorf("instalar Dokploy %s: %w", dokployVersion, err)
	}
	if _, err := c.commands.capture("", append(homePloyDocker(), "service", "inspect", "dokploy", "--format", "{{.Spec.Name}}")...); err != nil {
		return fmt.Errorf("confirmar serviço do Dokploy: %w", err)
	}
	fmt.Fprintln(c.output, "Serviço criado. Inicialize a conta pelo túnel SSH, configure o acesso pelo Cloudflare e mantenha a porta 3000 bloqueada no provedor.")
	return nil
}

func downloadDokployInstaller() ([]byte, error) {
	client := http.Client{Timeout: 20 * time.Second}
	resp, err := client.Get(dokployInstallerURL)
	if err != nil {
		return nil, fmt.Errorf("baixar instalador Dokploy: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("baixar instalador Dokploy: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(body)
	if hex.EncodeToString(sum[:]) != dokployInstallerSHA {
		return nil, errors.New("SHA-256 do instalador Dokploy não corresponde à versão revisada; não executado")
	}
	return body, nil
}
