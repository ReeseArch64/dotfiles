package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var homeProdDockerPackages = []string{"docker", "docker-compose", "docker-buildx", "lazydocker"}

func configureHomeProdDocker(c *sshConsole) error {
	fmt.Fprintln(c.output, "Pacotes:", strings.Join(homeProdDockerPackages, ", "))
	fmt.Fprintln(c.output, "Usar 127.0.0.1 como endereço padrão de publicação. A ação não inicia nem habilita o Docker e não altera o firewall.")
	if err := c.confirm("Preparar Docker e Compose sem iniciar serviços nem publicar portas?"); err != nil {
		return err
	}
	if err := c.ensurePackages(homeProdDockerPackages...); err != nil {
		return err
	}
	if err := managedBackup("Docker", c.commands.interactive).prepare(); err != nil {
		return err
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	return c.commands.interactive("sudo", "--", executable, "--apply-docker")
}

func checkHomeProdDockerStopped(commands sshCommands) error {
	for _, unit := range []string{dockerService, "docker.socket"} {
		output, err := commands.capture("", "systemctl", "show", "--property=ActiveState,UnitFileState", "--", unit)
		if err != nil {
			return err
		}
		properties := map[string]string{}
		for line := range strings.SplitSeq(output, "\n") {
			if key, value, ok := strings.Cut(line, "="); ok {
				properties[key] = value
			}
		}
		state, boot := properties["ActiveState"], properties["UnitFileState"]
		if (state != "inactive" && state != "failed") || (boot != "disabled" && boot != "masked" && boot != "masked-runtime" && boot != "static") {
			return fmt.Errorf("%s não está parado e desabilitado (%s/%s); revise a instalação existente antes de preparar o Docker", unit, state, boot)
		}
	}
	return nil
}

func homeProdDockerConfig(previous []byte) ([]byte, error) {
	const binding = "com.docker.network.bridge.host_binding_ipv4"
	readObject := func(data json.RawMessage) (map[string]json.RawMessage, error) {
		object := make(map[string]json.RawMessage)
		if len(data) == 0 {
			return object, nil
		}
		if err := json.Unmarshal(data, &object); err != nil {
			return nil, err
		}
		if object == nil {
			return nil, errors.New("objeto JSON esperado no daemon.json")
		}
		return object, nil
	}
	config, err := readObject(previous)
	if err != nil {
		return nil, err
	}
	if value := config["hosts"]; len(value) != 0 {
		var hosts []string
		if err := json.Unmarshal(value, &hosts); err != nil {
			return nil, err
		}
		for _, host := range hosts {
			if !strings.HasPrefix(host, "unix://") {
				return nil, errors.New("daemon.json já define um listener não Unix; revise hosts antes de preparar o Docker")
			}
		}
	}
	networks, err := readObject(config["default-network-opts"])
	if err != nil {
		return nil, err
	}
	bridge, err := readObject(networks["bridge"])
	if err != nil {
		return nil, err
	}
	local := json.RawMessage(`"127.0.0.1"`)
	config["ip"], bridge[binding] = local, local
	networks["bridge"], err = json.Marshal(bridge)
	if err != nil {
		return nil, err
	}
	config["default-network-opts"], err = json.Marshal(networks)
	if err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(config, "", "  ")
	return append(data, '\n'), err
}

func applyHomeProdDocker(directory string, commands sshCommands, output io.Writer, save func([]byte) (string, error)) error {
	if err := checkHomeProdDockerStopped(commands); err != nil {
		return err
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		return err
	}
	info, err := os.Lstat(directory)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("%s precisa ser um diretório real", directory)
	}
	target := filepath.Join(directory, "daemon.json")
	if err := sshRegular(target, true); err != nil {
		return err
	}
	previous, err := os.ReadFile(target)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if previous != nil && len(bytes.TrimSpace(previous)) == 0 {
		return errors.New("daemon.json existente está vazio; revise o arquivo")
	}
	config, err := homeProdDockerConfig(previous)
	if err != nil {
		return fmt.Errorf("ler daemon.json: %w", err)
	}
	work, err := os.MkdirTemp(directory, ".dotfiles-docker-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	candidate := filepath.Join(work, "daemon.json")
	if err := os.WriteFile(candidate, config, 0600); err != nil {
		return err
	}
	if _, err := commands.capture("", "dockerd", "--validate", "--config-file", candidate); err != nil {
		return fmt.Errorf("validar daemon.json sem iniciar o Docker: %w", err)
	}
	if !bytes.Equal(previous, config) {
		if previous != nil {
			path, err := save(previous)
			if err != nil {
				return err
			}
			fmt.Fprintln(output, "Backup da configuração anterior:", path)
		}
		if err := os.Rename(candidate, target); err != nil {
			return err
		}
	}
	fmt.Fprintln(output, "Docker preparado. O daemon e o socket não foram iniciados nem habilitados, e nenhuma regra de firewall mudou.")
	return nil
}
