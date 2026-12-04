package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

//go:embed assets/homeploy/*.yaml
var homePloyCompose embed.FS

type homePloyService struct {
	id, title, desc string
	page            screen
	networks        []string
	passwords       []string
}

var homePloyServices = []homePloyService{
	{"postgresql", "PostgreSQL", "Cadastrar instância privada com dados persistentes", screenPloyData, []string{"homeploy-data"}, []string{"POSTGRES_PASSWORD"}},
	{"mysql", "MySQL", "Cadastrar MySQL 8.4 LTS na rede privada", screenPloyData, []string{"homeploy-data"}, []string{"MYSQL_ROOT_PASSWORD"}},
	{"rabbitmq", "RabbitMQ", "Cadastrar broker e painel na rede privada", screenPloyData, []string{"homeploy-data"}, []string{"RABBITMQ_DEFAULT_PASS"}},
	{"redis", "Redis", "Cadastrar Redis com senha e persistência", screenPloyData, []string{"homeploy-data"}, []string{"REDIS_PASSWORD"}},
	{"cloudbeaver", "CloudBeaver", "Cadastrar painel de bancos sem porta pública", screenPloyServices, []string{"homeploy-data", "homeploy-admin"}, nil},
	{"mailpit", "Mailpit", "Capturar e-mails de teste sem relay externo", screenPloyServices, []string{"homeploy-mail"}, nil},
	{"cloudflared", "Cloudflare Tunnel", "Ativar o conector compartilhado para painéis e APIs", screenPloyInfra, []string{"homeploy-admin", "dokploy-network"}, nil},
}

func homePloyServiceNamed(name string) (homePloyService, bool) {
	for _, service := range homePloyServices {
		if service.id == name {
			return service, true
		}
	}
	return homePloyService{}, false
}

func homePloyServiceItems(page screen) []menuItem {
	var items []menuItem
	for _, service := range homePloyServices {
		if service.page == page {
			items = append(items, menuItem{title: service.title, desc: service.desc, action: "homeploy-" + service.id})
		}
	}
	return items
}

func setupHomePloyService(c *sshConsole, service homePloyService) error {
	config, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(config) {
		return errors.New("não foi possível localizar a configuração do usuário")
	}
	dir := filepath.Join(config, "dotfiles", "homeploy", service.id)
	prompt := "Cadastrar " + service.title + " no Dokploy sem publicar portas no host?"
	if service.id == "cloudflared" {
		fmt.Fprintln(c.output, "Crie antes as aplicações e políticas no Cloudflare Access. Configure o túnel remoto para encaminhar apenas os domínios desejados.")
		prompt = "Subir ou atualizar o conector Cloudflare fora do Dokploy?"
	}
	if err := c.confirm(prompt); err != nil {
		return err
	}
	unlock, err := lockOperation("homeploy-docker", "serviços do HomePloy")
	if err != nil {
		return err
	}
	defer unlock()
	return configureHomePloyService(c, service, dir, c.readTunnelToken, func(template string, credentials []byte) error {
		return registerHomePloyService(c, service, template, credentials)
	})
}

func configureHomePloyService(c *sshConsole, service homePloyService, dir string, readToken func() ([]byte, error), register func(string, []byte) error) error {
	docker := homePloyDocker()
	state, err := c.commands.capture("", append(docker, "info", "--format", "{{.Swarm.LocalNodeState}} {{.Swarm.ControlAvailable}}")...)
	if err != nil || strings.TrimSpace(state) != "active true" {
		return errors.New("configure o Docker local e instale o Dokploy antes de iniciar os serviços (Swarm manager obrigatório)")
	}
	if _, err := c.commands.capture("", append(docker, "network", "inspect", "dokploy-network", "--format", "{{.Name}}")...); err != nil {
		return errors.New("rede do Dokploy ausente; confirme a instalação antes de prosseguir")
	}
	if service.id != "cloudflared" {
		if err := checkHomePloyStandalone(c.commands, service.id); err != nil {
			return err
		}
	}
	for _, network := range service.networks {
		if err := ensureHomePloyNetwork(c.commands, network); err != nil {
			return err
		}
	}
	template, err := homePloyCompose.ReadFile("assets/homeploy/" + service.id + ".yaml")
	if err != nil {
		return err
	}
	if err := privateBackupDirectory(dir); err != nil {
		return err
	}
	if service.id == "cloudflared" {
		if err := ensureTunnelToken(dir, "", readToken); err != nil {
			return err
		}
		return startComposeProject(c, docker, dir, "homeploy-cloudflared", string(template))
	}
	var credentials []byte
	if len(service.passwords) != 0 {
		if err := checkHomePloyCredentialRestore(c.commands, service.id, dir); err != nil {
			return err
		}
		if err := ensureHomePloyCredentials(dir, service.passwords); err != nil {
			return err
		}
		path := filepath.Join(dir, "credentials.env")
		credentials, err = os.ReadFile(path)
		if err != nil {
			return err
		}
		defer clear(credentials)
		fmt.Fprintln(c.output, "Credenciais iniciais (arquivo privado):", path)
	}
	volume := "homeploy-" + service.id + "_data"
	if service.id == "cloudbeaver" {
		volume = "homeploy-cloudbeaver_workspace"
	}
	if _, err := c.commands.capture("", append(docker, "volume", "create", "--driver", "local", volume)...); err != nil {
		return fmt.Errorf("preparar volume %s: %w", volume, err)
	}
	return register(string(template), credentials)
}

func checkHomePloyStandalone(commands sshCommands, id string) error {
	project := "homeploy-" + id
	containers, err := commands.capture("", append(homePloyDocker(), "ps", "-aq", "--filter", "label=com.docker.compose.project="+project)...)
	if err != nil {
		return fmt.Errorf("verificar Compose antigo de %s: %w", id, err)
	}
	if strings.TrimSpace(containers) != "" {
		return fmt.Errorf("projeto Compose avulso %s já existe; faça backup e remova os contêineres sem apagar o volume antes de importar", project)
	}
	return nil
}

func ensureHomePloyNetwork(commands sshCommands, name string) error {
	docker := homePloyDocker()
	inspect := func() (string, error) {
		return commands.capture("", append(docker, "network", "inspect", name, "--format", "{{json .}}")...)
	}
	data, err := inspect()
	if err != nil && name != "dokploy-network" {
		if _, err := commands.capture("", append(docker, "network", "create", "--driver", "overlay", "--attachable", "--internal", name)...); err != nil {
			return fmt.Errorf("criar rede privada %s: %w", name, err)
		}
		data, err = inspect()
	}
	if err != nil {
		return fmt.Errorf("consultar rede %s: %w", name, err)
	}
	var network struct {
		Name, Driver, Scope  string
		Internal, Attachable bool
	}
	if json.Unmarshal([]byte(data), &network) != nil || network.Name != name || network.Driver != "overlay" || network.Scope != "swarm" || !network.Attachable || network.Internal != (name != "dokploy-network") {
		return fmt.Errorf("rede %s não corresponde ao perfil esperado; nenhuma alteração foi feita na rede existente", name)
	}
	return nil
}

func checkHomePloyCredentialRestore(commands sshCommands, id, dir string) error {
	if _, err := os.Lstat(filepath.Join(dir, "credentials.env")); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	volume := "homeploy-" + id + "_data"
	volumes, err := commands.capture("", append(homePloyDocker(), "volume", "ls", "--quiet", "--filter", "name="+volume)...)
	if err != nil {
		return fmt.Errorf("consultar volumes antes de criar as credenciais: %w", err)
	}
	if slices.Contains(strings.Fields(volumes), volume) {
		return fmt.Errorf("volume %s já existe sem credentials.env; restaure as credenciais originais antes de prosseguir", volume)
	}
	return nil
}

func ensureHomePloyCredentials(dir string, keys []string) error {
	path := filepath.Join(dir, "credentials.env")
	info, err := os.Lstat(path)
	if err == nil {
		owner, ok := info.Sys().(*syscall.Stat_t)
		if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || info.Size() > 4096 || !ok || owner.Uid != uint32(os.Geteuid()) {
			return errors.New("credentials.env precisa ser um arquivo regular privado (0600)")
		}
		file, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		defer clear(file)
		remaining := slices.Clone(keys)
		for line := range strings.SplitSeq(strings.TrimSpace(string(file)), "\n") {
			key, secret, ok := strings.Cut(line, "=")
			index := slices.Index(remaining, key)
			if !ok || index < 0 || len(secret) != 64 {
				return errors.New("credentials.env inválido; preserve ou restaure as credenciais iniciais")
			}
			if _, err := hex.DecodeString(secret); err != nil {
				return errors.New("credentials.env inválido; preserve ou restaure as credenciais iniciais")
			}
			remaining = slices.Delete(remaining, index, index+1)
		}
		if len(remaining) != 0 {
			return errors.New("credentials.env incompleto; restaure as credenciais iniciais")
		}
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var file []byte
	defer func() { clear(file) }()
	for _, key := range keys {
		file = append(file, key+"="...)
		var secret [32]byte
		if _, err := rand.Read(secret[:]); err != nil {
			return err
		}
		file = hex.AppendEncode(file, secret[:])
		clear(secret[:])
		file = append(file, '\n')
	}
	return writeConfigAtomic(path, file, 0600)
}
