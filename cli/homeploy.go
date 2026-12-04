package main

import (
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
)

func homePloyMenuItems(page screen) []menuItem {
	switch page {
	case screenPloyInfra:
		items := []menuItem{
			{title: "Docker", desc: "Instalar Engine e Compose pelo APT", action: "homeploy-docker"},
			{title: "Dokploy", desc: "Instalar a plataforma de deploy em um host novo", action: "homeploy-dokploy"},
		}
		return append(items, homePloyServiceItems(page)...)
	case screenPloyServices:
		items := []menuItem{{title: screenTitles[screenPloyData], desc: "Subir instâncias privadas reutilizáveis", goTo: screenPloyData}}
		return append(items, homePloyServiceItems(page)...)
	default:
		return homePloyServiceItems(page)
	}
}

func runHomePloyAction(p profile, args []string, console sshConsole) error {
	if !p.isHomePloy(systemOSID()) {
		return errors.New("ação disponível apenas no perfil HomePloy com Ubuntu")
	}
	if len(args) == 2 {
		switch args[0] {
		case "prepare-ssh", "harden-ssh", "apply-firewall":
			return runPrivilegedServerAction(p, "ubuntu", args[0], args[1])
		}
	}
	if len(args) != 1 || os.Geteuid() == 0 {
		return errors.New("execute a ação pelo menu HomePloy como usuário administrador sem sudo")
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
		return configureServerSSH(&console, account.Username, p, "ubuntu")
	case "firewall":
		return configureVPSFirewall(&console, os.Getenv("SSH_CONNECTION"), "ubuntu", p.prefix)
	case "fish":
		return configureHomePloyFish(&console, account.Username)
	case "fastfetch":
		return configureHomelabTerminal(&console, account.Username, false)
	case "docker":
		return configureHomePloyDocker(&console, account.Username)
	case "dokploy":
		return configureHomePloyDokploy(&console)
	default:
		if service, ok := homePloyServiceNamed(args[0]); ok {
			return setupHomePloyService(&console, service)
		}
		return errors.New("ação HomePloy inválida")
	}
}

func configureHomePloyFish(c *sshConsole, username string) error {
	source := dotfilesAsset(c.home, "ubuntu", "homelab", "fish", "config.fish")
	config, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(config) {
		return errors.New("não foi possível localizar a configuração do usuário")
	}
	if err := sshRegular(source, false); err != nil {
		return err
	}
	if err := c.confirm("Aplicar Fish como shell de login? Mantenha a sessão atual aberta para testar outro login."); err != nil {
		return err
	}
	if err := c.ensureUbuntuPackages("fish"); err != nil {
		return err
	}
	if _, err := c.commands.capture("", homelabFishShell, "--no-config", "--no-execute", source); err != nil {
		return fmt.Errorf("validar configuração Fish: %w", err)
	}
	if err := applyHomelabTerminalConfig(c, "Fish", "fish", source, filepath.Join(config, "fish", "config.fish")); err != nil {
		return err
	}
	return setHomelabFishLogin(c, username)
}
