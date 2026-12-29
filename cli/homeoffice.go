package main

import (
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// The HomeOffice is an Arch VPS used as a virtual office. It only offers base
// packages, the administrator account, SSH, the firewall, GPG, Git, Mise, the
// Cloudflare CLI, Docker and Paperclip behind its own tunnel.

const (
	homeOfficeSSHKeyName = "id_homeoffice"
	homeOfficeHost       = "homeoffice.reesearch64.com"
	homeOfficeURL        = "https://" + homeOfficeHost + "/"
	homeOfficeAccessTeam = "reesearch64-homeprod.cloudflareaccess.com"
	homeOfficeProject    = "homeoffice-paperclip"
)

//go:embed assets/homeoffice-paperclip.compose.yaml
var homeOfficePaperclipCompose string

var homeOfficeMisePackages = []string{"base-devel", "curl", "git", "unzip"}

var homeOfficeActions = map[string]bool{
	"homeprod-packages": true, "homeprod-user": true, "firewall": true,
	"configure": true, "generate": true, "add": true, "list": true, "remove": true,
	"setup-gpg": true, "setup-git": true, "setup-mise": true,
	"setup-docker": true, "enable-docker": true, "setup-paperclip": true,
}

func (p profile) supportsHomeOfficeAction(action string) bool {
	if command, ok := strings.CutPrefix(action, "mise-login-"); ok {
		return p.supportsMiseLogin(command)
	}
	return homeOfficeActions[action]
}

func runHomeOfficeAction(device profile, args []string, console sshConsole) error {
	osID := systemOSID()
	if device.prefix != "homeoffice" || osID != "arch" {
		return errors.New("ação disponível apenas no HomeOffice com Arch Linux")
	}
	if len(args) == 2 {
		switch args[0] {
		case "prepare-ssh", "harden-ssh", "apply-firewall":
			return runPrivilegedServerAction(device, osID, args[0], args[1])
		}
	}
	if len(args) != 1 {
		return errors.New("ação HomeOffice inválida")
	}
	switch args[0] {
	case "packages":
		return installArchBase(&console, os.Geteuid() == 0, homeProdBasePackages)
	case "user":
		return configureVPSUser(&console, device.prefix)
	case "apply-user":
		return runHomeProdUserSetup(&console, osID)
	}
	if args[0] == "apply-enable-docker" {
		account, err := sudoAccount()
		if err != nil {
			return err
		}
		unlock, err := lockOperation("system-docker", "Docker")
		if err != nil {
			return err
		}
		defer unlock()
		return enableHomeProdDocker("/etc/docker/daemon.json", account.Username, "/usr/lib/modules", console.commands, console.output)
	}
	if os.Geteuid() == 0 {
		return errors.New("execute a ação no HomeOffice como usuário normal")
	}
	account, err := user.Current()
	if err != nil {
		return err
	}
	if !filepath.IsAbs(account.HomeDir) {
		return errors.New("a pasta pessoal precisa ter um caminho absoluto")
	}
	console.home = account.HomeDir
	switch args[0] {
	case "ssh":
		return configureServerSSH(&console, account.Username, device, osID)
	case "firewall":
		return configureVPSFirewall(&console, os.Getenv("SSH_CONNECTION"), osID, device.prefix)
	case "generate":
		console.keyName = homeOfficeSSHKeyName
		return configureHomeProdIdentity(&console, managedBackup("SSH", console.commands.interactive))
	case "setup-docker", "enable-docker":
		return runHomeProdTools(&console, args[0])
	case "setup-paperclip":
		return setupHomeOfficePaperclip(&console)
	}
	return errors.New("ação HomeOffice inválida")
}

// runGPGSetup creates or reuses the signing key without touching the Git
// configuration. Configurar Git then picks up the same key.
func runGPGSetup(p profile, console sshConsole) error {
	if p.prefix != "homeoffice" || systemOSID() != "arch" || os.Geteuid() == 0 {
		return errors.New("configure o GPG no HomeOffice como usuário normal")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	console.home = home
	hostname, err := os.Hostname()
	if err != nil {
		return err
	}
	if err := console.ensurePackages("gnupg"); err != nil {
		return err
	}
	return configureGPG(console, dotfilesAsset(home, "cachyos", "git", ".gitconfig"), hostname)
}

func configureGPG(console sshConsole, template, hostname string) error {
	global := func(key string) string {
		value, _ := console.commands.capture("", "git", "config", "--global", "--includes", "--get", key)
		return strings.TrimSpace(value)
	}
	name := global("user.name")
	if name == "" {
		value, err := console.commands.capture("", "git", "config", "--no-includes", "--file", template, "--get", "user.name")
		if err != nil {
			return err
		}
		name = strings.TrimSpace(value)
	}
	if name == "" || strings.ContainsAny(name+hostname, "\r\n\x00<>()") {
		return errors.New("identidade inválida para a chave GPG")
	}
	key, err := gitSigningKey(console, name, personalEmail, hostname, global("user.signingkey"))
	if err != nil {
		return err
	}
	fmt.Fprintln(console.output, "Chave GPG de assinatura:", key)
	fmt.Fprintln(console.output, "Para copiar a chave pública: gpg --armor --export", key)
	return nil
}

func homeOfficeAccessRedirect(response *http.Response) bool {
	if !cloudflareAccessRedirect(response) {
		return false
	}
	location, _ := response.Location()
	return strings.EqualFold(location.Hostname(), homeOfficeAccessTeam) &&
		location.Path == "/cdn-cgi/access/login/"+homeOfficeHost
}

func setupHomeOfficePaperclip(c *sshConsole) error {
	fmt.Fprintln(c.output, "Subir o Paperclip e o Cloudflare Tunnel do HomeOffice. A CLI não cria tunnel, DNS nem Access.")
	if err := c.confirm("Subir ou atualizar o Paperclip privado, sem montar credenciais pessoais nem o socket Docker?"); err != nil {
		return err
	}
	dir := homeProdPaperclipDir(c.home)
	unlock, err := lockOperation(dir, "Paperclip")
	if err != nil {
		return err
	}
	defer unlock()
	return configureHomeOfficePaperclip(c, dir, func() error {
		return checkHomeProdAccess(homeOfficeURL, "Paperclip", homeOfficeAccessRedirect)
	}, c.readTunnelToken)
}

func configureHomeOfficePaperclip(c *sshConsole, dir string, checkAccess func() error, readToken func() ([]byte, error)) error {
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
	if err := ensurePaperclipSecrets(c.commands, docker, dir, homeOfficeProject+"_data"); err != nil {
		return err
	}
	if err := ensureTunnelToken(dir, "", readToken); err != nil {
		return err
	}
	bootstrap := strings.ReplaceAll(paperclipBootstrapConfig, "paperclip.reesearch64.com", homeOfficeHost)
	if err := writeConfigAtomic(filepath.Join(dir, "bootstrap.json"), []byte(bootstrap), 0600); err != nil {
		return fmt.Errorf("preparar configuração de bootstrap do Paperclip: %w", err)
	}
	profile, err := preparePaperclipRuntime(dir)
	if err != nil {
		return err
	}
	compose := strings.ReplaceAll(homeOfficePaperclipCompose, "@PAPERCLIP_SECCOMP@", strconv.Quote("seccomp:"+profile))
	if err := startComposeProject(c, docker, dir, homeOfficeProject, compose); err != nil {
		return err
	}
	fmt.Fprintln(c.output, "Abra", homeOfficeURL, "no navegador do seu computador.")
	return nil
}
