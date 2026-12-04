package main

import (
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const homeProdPortainerURL = "https://portainer.reesearch64.com/"

//go:embed assets/homeprod-portainer.compose.yaml
var homeProdPortainerCompose string

func setupHomeProdPortainer(c *sshConsole) error {
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	if !filepath.IsAbs(config) {
		return errors.New("o diretório de configuração precisa ter caminho absoluto")
	}
	dir := filepath.Join(config, "dotfiles", "portainer")
	unlock, err := lockOperation(dir, "Portainer")
	if err != nil {
		return err
	}
	defer unlock()
	return configureHomeProdPortainer(c, dir, checkHomeProdPortainerAccess, c.readTunnelToken)
}

func configureHomeProdPortainer(c *sshConsole, dir string, checkAccess func() error, readToken func() ([]byte, error)) error {
	fmt.Fprintln(c.output, "O Portainer administra o Docker da VPS com acesso ao socket local. A porta 9443 fica em 127.0.0.1 e o domínio exige Cloudflare Access.")
	if err := c.confirm("Subir ou atualizar o Portainer e o conector dedicado?"); err != nil {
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
		return fmt.Errorf("preparar diretório privado do Portainer: %w", err)
	}
	if err := ensureTunnelToken(dir, "", readToken); err != nil {
		return err
	}
	if err := startHomeProdTunnelStack(c, docker, dir, "homeprod-portainer", homeProdPortainerCompose); err != nil {
		return err
	}
	fmt.Fprintln(c.output, "Abra", homeProdPortainerURL, "no navegador do seu computador.")
	return nil
}

func checkHomeProdPortainerAccess() error {
	return checkHomeProdAccess(homeProdPortainerURL, "Portainer", portainerAccessRedirect)
}

func portainerAccessRedirect(response *http.Response) bool {
	if !cloudflareAccessRedirect(response) {
		return false
	}
	location, _ := response.Location()
	return strings.EqualFold(location.Hostname(), "reesearch64-homeprod.cloudflareaccess.com") &&
		location.Path == "/cdn-cgi/access/login/portainer.reesearch64.com"
}
