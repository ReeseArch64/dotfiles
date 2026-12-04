package main

import (
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

const homeProdSSHKeyName = "id_homeprod"

var homeProdTerminalPackages = []string{"bat", "jq", "ripgrep", "fd", "fzf", "ncdu", "eza", "btop", "tmux", "tree"}

func homeProdMenuItem(page screen, item menuItem) bool {
	if item.action == "" {
		switch item.goTo {
		case screenSystem, screenFish, screenFastfetch, screenPrograms, screenEssentials,
			screenTerminalTools, screenProgramming, screenGit, screenMise, screenMiseLogins, screenDocker:
			return true
		}
		_, login := miseLoginForScreen(item.goTo)
		return page == screenMiseLogins && login
	}
	switch item.action {
	case "essential-tools", "terminal-tools", "setup-git", "setup-mise",
		"setup-fish", "setup-fastfetch", "setup-docker":
		return true
	case "generate":
		return page == screenSSH
	}
	login, ok := miseLoginForScreen(page)
	return ok && item.action == "mise-login-"+login.argv[0]
}

func runHomeProdTools(c *sshConsole, action string) error {
	if os.Geteuid() == 0 {
		return errors.New("execute a ação no HomeProd como usuário normal")
	}
	account, err := user.Current()
	if err != nil {
		return err
	}
	if !filepath.IsAbs(account.HomeDir) {
		return errors.New("a pasta pessoal precisa ter um caminho absoluto")
	}
	c.home = account.HomeDir
	switch action {
	case "generate":
		return generateHomeProdIdentity(c)
	case "terminal-tools":
		fmt.Fprintln(c.output, "Pacotes de terminal da VPS:", strings.Join(homeProdTerminalPackages, ", "))
		return c.ensurePackages(homeProdTerminalPackages...)
	case "setup-fish", "setup-fastfetch":
		return configureHomeProdTerminal(c, account.Username, action == "setup-fish")
	case "setup-docker":
		return configureHomeProdDocker(c)
	case "enable-docker":
		return confirmHomeProdDockerStart(c)
	case "setup-kuma":
		return setupHomeProdKuma(c)
	case "setup-portainer":
		return setupHomeProdPortainer(c)
	default:
		return errors.New("ferramenta do HomeProd inválida")
	}
}

func generateHomeProdIdentity(c *sshConsole) error {
	c.keyName = homeProdSSHKeyName
	fmt.Fprintln(c.output, "Identidade de saída do HomeProd. As chaves autorizadas para entrar na VPS não serão alteradas.")
	return c.generate()
}

func configureHomeProdTerminal(c *sshConsole, username string, fish bool) error {
	config := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(config) {
		config = filepath.Join(c.home, ".config")
	}
	if fish {
		source := dotfilesAsset(c.home, "arch", "homeprod", "fish", "config.fish")
		if err := sshRegular(source, false); err != nil {
			return err
		}
		if err := c.confirm("Aplicar a configuração do Fish e usá-lo como shell nas novas sessões SSH?"); err != nil {
			return err
		}
		if err := c.ensurePackages("fish"); err != nil {
			return err
		}
		if _, err := c.commands.capture("", "/usr/bin/fish", "--no-config", "--no-execute", source); err != nil {
			return fmt.Errorf("validar configuração do Fish: %w", err)
		}
		if err := applyHomelabTerminalConfig(c, "Fish", "fish", source, filepath.Join(config, "fish", "config.fish")); err != nil {
			return err
		}
		if err := setHomelabFishLogin(c, username); err != nil {
			return err
		}
		fmt.Fprintln(c.output, "Fish configurado. Abra uma nova sessão SSH para usá-lo.")
		return nil
	}
	source := dotfilesAsset(c.home, "arch", "homeprod", "fastfetch", "config.jsonc")
	if err := sshRegular(source, false); err != nil {
		return err
	}
	if err := c.ensurePackages(archFastfetchPackages...); err != nil {
		return err
	}
	if err := ensureProfilePhoto(cachyosAsset(c.home, "fastfetch", "face.jpg"), filepath.Join(c.home, ".face"), filepath.Join(c.home, "fastfetch")); err != nil {
		return err
	}
	return applyHomelabTerminalConfig(c, "Fastfetch", "fastfetch", source, filepath.Join(config, "fastfetch", "config.jsonc"))
}
