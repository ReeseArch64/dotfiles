package main

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/charmbracelet/x/term"
)

const homeProdKumaURL = "https://uptime.reesearch64.com/"

//go:embed assets/homeprod-kuma.compose.yaml
var homeProdKumaCompose string

var cloudflareTunnelTokenPattern = regexp.MustCompile(`^[A-Za-z0-9_+/-]+={0,2}$`)

func validTunnelToken(data []byte) bool {
	return len(data) >= 80 && len(data) <= 8192 && cloudflareTunnelTokenPattern.Match(data)
}

func setupHomeProdKuma(c *sshConsole) error {
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(config, "dotfiles", "uptime-kuma")
	if !filepath.IsAbs(dir) {
		return errors.New("o diretório de configuração precisa ter caminho absoluto")
	}
	unlock, err := lockOperation(dir, "Uptime Kuma")
	if err != nil {
		return err
	}
	defer unlock()
	return configureHomeProdKuma(c, dir, checkHomeProdKumaAccess, c.readTunnelToken)
}

func configureHomeProdKuma(c *sshConsole, dir string, checkAccess func() error, readToken func() ([]byte, error)) error {
	fmt.Fprintln(c.output, "Subir Uptime Kuma e o conector do túnel existente. A CLI não cria DNS nem altera o Cloudflare Access.")
	fmt.Fprintln(c.output, "A porta 3001 fica em 127.0.0.1; o volume do Kuma é preservado. O painel usa", homeProdKumaURL)
	if err := c.confirm("Subir ou atualizar a stack privada do Uptime Kuma?"); err != nil {
		return err
	}
	docker, err := homeProdLoopbackDocker(c)
	if err != nil {
		return err
	}
	if err := checkAccess(); err != nil {
		return err
	}
	if err := privateBackupDirectory(dir); err != nil {
		return fmt.Errorf("preparar diretório privado do Uptime Kuma: %w", err)
	}
	legacy := filepath.Join(c.home, "services", "homeprod-kuma", "secrets", "cloudflared.token")
	if err := ensureTunnelToken(dir, legacy, readToken); err != nil {
		return err
	}
	if err := startHomeProdTunnelStack(c, docker, dir, "homeprod-kuma", homeProdKumaCompose); err != nil {
		return err
	}
	fmt.Fprintln(c.output, "Abra", homeProdKumaURL, "pelo Cloudflare Access. Para gerir os contêineres via SSH, use lazydocker.")
	return nil
}

func homeProdLoopbackDocker(c *sshConsole) ([]string, error) {
	// Target the local daemon even if a remote Docker context is configured.
	docker := []string{"env", "-u", "DOCKER_CONTEXT", "docker", "--host", "unix:///var/run/docker.sock"}
	version, err := c.commands.capture("", append(docker, "version", "--format", "{{.Server.Version}}")...)
	if err != nil {
		return nil, fmt.Errorf("acessar o Docker local (confira o serviço e reconecte por SSH após entrar no grupo docker): %w", err)
	}
	major, _, _ := strings.Cut(strings.TrimSpace(version), ".")
	if n, err := strconv.Atoi(major); err != nil || n < 28 {
		return nil, errors.New("Docker Engine 28 ou mais novo é necessário para publicar somente em loopback")
	}
	return docker, nil
}

func startHomeProdTunnelStack(c *sshConsole, docker []string, dir, project, template string) error {
	compose := strings.NewReplacer("@UID@", strconv.Itoa(os.Geteuid()), "@GID@", strconv.Itoa(os.Getegid())).Replace(template)
	args := append(docker, "compose", "--project-name", project, "--project-directory", dir, "--env-file", "/dev/null", "-f", "-")
	if _, err := c.commands.capture(compose, append(args, "config", "--quiet")...); err != nil {
		return fmt.Errorf("validar Docker Compose de %s: %w", project, err)
	}
	if _, err := c.commands.capture(compose, append(args, "up", "-d")...); err != nil {
		return fmt.Errorf("subir %s e conector: %w", project, err)
	}
	status, err := c.commands.capture(compose, append(args, "ps")...)
	if err != nil {
		return fmt.Errorf("stack iniciada, mas não foi possível consultar o estado dos contêineres: %w", err)
	}
	fmt.Fprintln(c.output, strings.TrimSpace(status))
	return nil
}

func checkHomeProdKumaAccess() error {
	return checkHomeProdAccess(homeProdKumaURL, "Uptime Kuma", cloudflareAccessRedirect)
}

func checkHomeProdAccess(url, app string, isAccessRedirect func(*http.Response) bool) error {
	client := http.Client{
		Timeout:       8 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	response, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("verificar o Cloudflare Access antes de iniciar a stack: %w", err)
	}
	defer response.Body.Close()
	if !isAccessRedirect(response) {
		return fmt.Errorf("o endereço de %s não redireciona para o Cloudflare Access esperado; confirme DNS e a política privada antes de iniciar", app)
	}
	return nil
}

func cloudflareAccessRedirect(response *http.Response) bool {
	location, err := response.Location()
	return err == nil && response.StatusCode >= 300 && response.StatusCode < 400 &&
		location.Scheme == "https" && location.User == nil &&
		(location.Port() == "" || location.Port() == "443") &&
		strings.HasSuffix(strings.ToLower(location.Hostname()), ".cloudflareaccess.com") &&
		strings.HasPrefix(location.Path, "/cdn-cgi/access/login/")
}

func ensureTunnelToken(dir, legacy string, readToken func() ([]byte, error)) error {
	path := filepath.Join(dir, "cloudflared.token")
	data, err := readPrivateTunnelToken(path)
	if err == nil {
		clear(data)
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if legacy != "" {
		data, err = readPrivateTunnelToken(legacy)
	}
	if errors.Is(err, os.ErrNotExist) {
		data, err = readToken()
	}
	defer clear(data)
	if err != nil {
		return err
	}
	if !validTunnelToken(bytes.TrimSpace(data)) {
		return errors.New("token do Cloudflare Tunnel inválido; informe somente o token do conector")
	}
	return writeConfigAtomic(path, bytes.TrimSpace(data), 0600)
}

func readPrivateTunnelToken(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || int(info.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() || info.Size() > 8192 {
		return nil, fmt.Errorf("o token precisa ser um arquivo privado do usuário atual (modo 0600): %s", path)
	}
	data, err := os.ReadFile(path)
	if err == nil && !validTunnelToken(bytes.TrimSpace(data)) {
		clear(data)
		return nil, errors.New("token do Cloudflare Tunnel salvo em formato inválido")
	}
	return data, err
}

func (c *sshConsole) readTunnelToken() ([]byte, error) {
	var data []byte
	read := func() error {
		tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
		if err != nil {
			return errors.New("abra uma sessão SSH interativa para informar o token do Cloudflare Tunnel")
		}
		defer tty.Close()
		fmt.Fprint(tty, "Token do Cloudflare Tunnel existente (entrada oculta): ")
		data, err = term.ReadPassword(tty.Fd())
		fmt.Fprintln(tty)
		return err
	}
	run := c.withTerminal
	if run == nil {
		run = func(fn func() error) error { return fn() }
	}
	err := run(read)
	return data, err
}
