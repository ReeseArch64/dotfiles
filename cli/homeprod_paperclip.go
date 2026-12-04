package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

const (
	homeProdPaperclipURL = "https://paperclip.reesearch64.com/"
	paperclipNetwork     = "homeprod-paperclip-ingress"
	kumaConnector        = "homeprod-kuma-cloudflared-1"
)

//go:embed assets/homeprod-paperclip.compose.yaml
var homeProdPaperclipCompose string

var paperclipSecrets = []string{"BETTER_AUTH_SECRET", "PAPERCLIP_TOOL_ACTION_SIGNING_SECRET"}

// The env-only server does not persist config.json, but the upstream invite CLI requires one.
const paperclipBootstrapConfig = `{
  "$meta": {"version": 1, "source": "configure", "updatedAt": "2026-12-02T00:00:00Z"},
  "database": {"mode": "embedded-postgres", "embeddedPostgresPort": 54329},
  "logging": {"mode": "file"},
  "server": {"deploymentMode": "authenticated", "exposure": "private"},
  "auth": {"baseUrlMode": "explicit", "publicBaseUrl": "https://paperclip.reesearch64.com"}
}
`

func homeProdPaperclipDir(home string) string {
	config := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(config) {
		config = filepath.Join(home, ".config")
	}
	return filepath.Join(config, "dotfiles", "paperclip")
}

func setupHomeProdPaperclip(c *sshConsole) error {
	if err := c.confirm("Subir ou atualizar o Paperclip privado, sem montar credenciais pessoais nem o socket Docker?"); err != nil {
		return err
	}
	dir := homeProdPaperclipDir(c.home)
	unlock, err := lockOperation(dir, "Paperclip")
	if err != nil {
		return err
	}
	defer unlock()
	return configureHomeProdPaperclip(c, dir, func() error {
		return checkHomeProdAccess(homeProdPaperclipURL, "Paperclip", paperclipAccessRedirect)
	})
}

func paperclipAccessRedirect(response *http.Response) bool {
	if !cloudflareAccessRedirect(response) {
		return false
	}
	location, _ := response.Location()
	return strings.EqualFold(location.Hostname(), "reesearch64-homeprod.cloudflareaccess.com") &&
		location.Path == "/cdn-cgi/access/login/paperclip.reesearch64.com"
}

func configureHomeProdPaperclip(c *sshConsole, dir string, checkAccess func() error) error {
	if runtime.GOARCH != "amd64" {
		return errors.New("o perfil seccomp do Paperclip foi validado apenas para Linux amd64")
	}
	docker, err := homeProdLoopbackDocker(c)
	if err != nil {
		return err
	}
	if err := checkAccess(); err != nil {
		return err
	}
	if err := privateBackupDirectory(dir); err != nil {
		return err
	}
	if err := ensurePaperclipSecrets(c.commands, docker, dir); err != nil {
		return err
	}
	if err := writeConfigAtomic(filepath.Join(dir, "bootstrap.json"), []byte(paperclipBootstrapConfig), 0600); err != nil {
		return fmt.Errorf("preparar configuração de bootstrap do Paperclip: %w", err)
	}
	if err := connectPaperclipIngress(c.commands, docker); err != nil {
		return err
	}
	profile, err := preparePaperclipRuntime(dir)
	if err != nil {
		return err
	}
	compose := strings.ReplaceAll(homeProdPaperclipCompose, "@PAPERCLIP_SECCOMP@", strconv.Quote("seccomp:"+profile))
	if err := startComposeProject(c, docker, dir, "homeprod-paperclip", compose); err != nil {
		return err
	}
	fmt.Fprintln(c.output, "Abra", homeProdPaperclipURL, "no navegador do seu computador. O executor e as credenciais de trabalho são configurados separadamente.")
	return nil
}

func ensurePaperclipSecrets(commands sshCommands, docker []string, dir string) error {
	path := filepath.Join(dir, "paperclip.env")
	info, err := os.Lstat(path)
	if err == nil {
		owner, ok := info.Sys().(*syscall.Stat_t)
		if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || !ok || owner.Uid != uint32(os.Geteuid()) || info.Size() > 512 {
			return errors.New("paperclip.env precisa ser um arquivo privado do usuário atual (0600)")
		}
		data, err := os.ReadFile(path)
		defer clear(data)
		if err != nil {
			return err
		}
		remaining := slices.Clone(paperclipSecrets)
		for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
			key, value, ok := strings.Cut(line, "=")
			i := slices.Index(remaining, key)
			if !ok || i < 0 || len(value) != 64 {
				return errors.New("paperclip.env inválido; restaure os segredos originais")
			}
			if _, err := hex.DecodeString(value); err != nil {
				return errors.New("paperclip.env inválido; restaure os segredos originais")
			}
			remaining = slices.Delete(remaining, i, i+1)
		}
		if len(remaining) != 0 {
			return errors.New("paperclip.env incompleto; restaure os segredos originais")
		}
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	const volume = "homeprod-paperclip_data"
	volumes, err := commands.capture("", append(docker, "volume", "ls", "--quiet", "--filter", "name="+volume)...)
	if err != nil {
		return fmt.Errorf("consultar volume do Paperclip: %w", err)
	}
	if slices.Contains(strings.Fields(volumes), volume) {
		return errors.New("volume do Paperclip existente sem paperclip.env; restaure os segredos antes de continuar")
	}
	var data []byte
	defer func() { clear(data) }()
	for _, name := range paperclipSecrets {
		var key [32]byte
		if _, err := rand.Read(key[:]); err != nil {
			return err
		}
		data = hex.AppendEncode(append(data, name+"="...), key[:])
		clear(key[:])
		data = append(data, '\n')
	}
	return writeConfigAtomic(path, data, 0600)
}

func connectPaperclipIngress(commands sshCommands, docker []string) error {
	networks, err := commands.capture("", append(docker, "inspect", kumaConnector, "--format", `{{range $name, $_ := .NetworkSettings.Networks}}{{$name}} {{end}}`)...)
	if err != nil {
		return errors.New("conector do Kuma não encontrado; inicie a stack do túnel compartilhado")
	}
	inspect := func() (string, error) {
		return commands.capture("", append(docker, "network", "inspect", paperclipNetwork, "--format", "{{.Driver}} {{.Scope}} {{.Internal}}")...)
	}
	properties, err := inspect()
	if err != nil {
		if _, err := commands.capture("", append(docker, "network", "create", "--driver", "bridge", paperclipNetwork)...); err != nil {
			return fmt.Errorf("criar rede do Paperclip: %w", err)
		}
		properties, err = inspect()
	}
	if err != nil || strings.TrimSpace(properties) != "bridge local false" {
		return errors.New("a rede do Paperclip precisa ser uma bridge local com saída para a Internet")
	}
	if !slices.Contains(strings.Fields(networks), paperclipNetwork) {
		if _, err := commands.capture("", append(docker, "network", "connect", paperclipNetwork, kumaConnector)...); err != nil {
			return fmt.Errorf("conectar o túnel do Kuma à rede do Paperclip: %w", err)
		}
	}
	return nil
}

func restorePaperclipIngress(c *sshConsole, docker []string) error {
	if _, err := os.Lstat(filepath.Join(homeProdPaperclipDir(c.home), "paperclip.env")); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	return connectPaperclipIngress(c.commands, docker)
}
