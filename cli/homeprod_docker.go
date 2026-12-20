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
	fmt.Fprintln(c.output, "Usar 127.0.0.1 como endereço padrão de publicação.")
	showHomeProdDockerStartPlan(c.output)
	if err := c.confirm("Configurar o Docker, ativar o serviço e conceder acesso ao usuário atual?"); err != nil {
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
	return c.loggedTerminal("sudo", "--", executable, "--apply-docker")
}

func showHomeProdDockerStartPlan(output io.Writer) {
	fmt.Fprintln(output, "Ativar docker.service agora e no boot. Contêineres existentes com política de reinício podem voltar a rodar e a publicar suas portas.")
	fmt.Fprintln(output, "Criar o grupo docker se estiver ausente e adicionar o usuário atual. O grupo permite usar Docker e LazyDocker sem sudo e concede acesso equivalente a root.")
}

func confirmHomeProdDockerStart(c *sshConsole) error {
	showHomeProdDockerStartPlan(c.output)
	if err := c.confirm("Ativar docker.service e conceder acesso ao usuário atual?"); err != nil {
		return err
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	flag := "--homeprod"
	if hostname, err := os.Hostname(); err == nil && identifyProfile(hostname).prefix == "homeoffice" {
		flag = "--homeoffice"
	}
	return c.loggedTerminal("sudo", "--", executable, flag, "apply-enable-docker")
}

func homeProdDockerHasLoopback(data []byte) bool {
	var config struct {
		IP       string                       `json:"ip"`
		Networks map[string]map[string]string `json:"default-network-opts"`
	}
	return json.Unmarshal(data, &config) == nil && config.IP == "127.0.0.1" && config.Networks["bridge"][homeProdDockerBinding] == "127.0.0.1"
}

func checkHomeProdKernelModules(modulesDir string, commands sshCommands) error {
	kernel, err := commands.capture("", "uname", "-r")
	if err != nil {
		return err
	}
	kernel = strings.TrimSpace(kernel)
	if kernel == "" || kernel == "." || kernel == ".." || filepath.Base(kernel) != kernel {
		return errors.New("não foi possível identificar a versão do kernel em execução")
	}
	path := filepath.Join(modulesDir, kernel)
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("faltam os módulos do kernel em execução (%s). Se o kernel foi atualizado, reinicie a VPS no kernel instalado antes de iniciar o Docker", kernel)
	}
	if err != nil {
		return fmt.Errorf("consultar módulos do kernel: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("diretório de módulos do kernel inválido: %s", path)
	}
	return nil
}

func enableHomeProdDocker(path, username, modulesDir string, commands sshCommands, output io.Writer) error {
	if err := sshRegular(path, false); err != nil {
		return fmt.Errorf("prepare o Docker em Configurar Docker antes de iniciar: %w", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if _, err := homeProdDockerConfig(data); err != nil {
		return fmt.Errorf("revisar daemon.json antes de iniciar: %w", err)
	}
	if !homeProdDockerHasLoopback(data) {
		return errors.New("daemon.json não tem a publicação padrão em 127.0.0.1; revise Configurar Docker antes de iniciar")
	}
	for _, unit := range []string{dockerService, "docker.socket"} {
		status, err := commands.capture("", "systemctl", "show", "--property=FragmentPath,DropInPaths", "--", unit)
		if err != nil {
			return err
		}
		var fragment string
		for line := range strings.SplitSeq(status, "\n") {
			if value, ok := strings.CutPrefix(line, "FragmentPath="); ok {
				fragment = value
			}
			if value, ok := strings.CutPrefix(line, "DropInPaths="); ok && value != "" {
				return fmt.Errorf("%s tem configurações adicionais; revise o serviço antes de iniciar manualmente", unit)
			}
		}
		if fragment != filepath.Join("/usr/lib/systemd/system", unit) {
			return fmt.Errorf("unidade %s diferente da fornecida pelo Arch; revise antes de iniciar manualmente", unit)
		}
	}
	if _, err := commands.capture("", "dockerd", "--validate", "--config-file", path); err != nil {
		return fmt.Errorf("validar daemon.json: %w", err)
	}
	if !isActive(dockerService, commands) {
		if err := checkHomeProdKernelModules(modulesDir, commands); err != nil {
			return err
		}
	}
	if _, err := commands.capture("", "groupadd", "--system", "--force", "docker"); err != nil {
		return fmt.Errorf("preparar grupo de sistema docker: %w", err)
	}
	if _, err := commands.capture("", "systemctl", "enable", "--now", dockerService); err != nil {
		if log, journalErr := commands.capture("", "journalctl", "-u", dockerService, "-b", "-n", "15", "--no-pager", "-o", "cat"); journalErr == nil && strings.TrimSpace(log) != "" {
			fmt.Fprintln(output, "Últimos registros do Docker:", "\n"+strings.TrimSpace(log))
		}
		return fmt.Errorf("ativar docker.service: %w", err)
	}
	fmt.Fprintln(output, "docker.service iniciado e habilitado no boot.")
	if err := commands.interactive("usermod", "-aG", "docker", "--", username); err != nil {
		return fmt.Errorf("o serviço já foi ativado, mas não foi possível adicionar %s ao grupo docker: %w", username, err)
	}
	fmt.Fprintf(output, "%s está no grupo docker. Abra uma nova sessão SSH para usar Docker e LazyDocker sem sudo.\n", username)
	return nil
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

const homeProdDockerBinding = "com.docker.network.bridge.host_binding_ipv4"

func homeProdDockerConfig(previous []byte) ([]byte, error) {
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
	config["ip"], bridge[homeProdDockerBinding] = local, local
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
	info, err := os.Lstat(directory)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err == nil && !info.IsDir() {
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
	if homeProdDockerHasLoopback(previous) {
		fmt.Fprintln(output, "daemon.json já está preparado; nenhuma configuração foi sobrescrita.")
		return nil
	}
	if err := checkHomeProdDockerStopped(commands); err != nil {
		return err
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		return err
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
	fmt.Fprintln(output, "daemon.json atualizado com publicação padrão em 127.0.0.1.")
	return nil
}
