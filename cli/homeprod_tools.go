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
	case "setup-paperclip":
		return setupHomeProdPaperclip(c)
	case "setup-obsidian-sync":
		return setupHomeProdObsidianSync(c, account.Username)
	default:
		return errors.New("ferramenta do HomeProd inválida")
	}
}

func generateHomeProdIdentity(c *sshConsole) error {
	return configureHomeProdIdentity(c, managedBackup("SSH", c.commands.interactive))
}

// configureHomeProdIdentity creates or reuses the server's single outbound
// key and points ~/.ssh/config at it. Without that file, ssh only tries the
// default key names and never offers ~/.ssh/id_homeprod to GitHub.
func configureHomeProdIdentity(c *sshConsole, location backupLocation) error {
	if c.keyName == "" {
		c.keyName = homeProdSSHKeyName
	}
	fmt.Fprintln(c.output, "Chave de saída desta VPS, usada pelo Git e por outros servidores. As chaves autorizadas para entrar na VPS não serão alteradas.")
	if err := location.prepare(); err != nil {
		return err
	}
	if err := c.ensurePackages("openssh"); err != nil {
		return err
	}
	directory, err := sshDirectory(c.home)
	if err != nil {
		return err
	}
	unlock, err := lockDirectory(directory, "SSH")
	if err != nil {
		return err
	}
	defer unlock()
	client := filepath.Join(directory, "config")
	if err := sshRegular(client, true); err != nil {
		return err
	}
	if err := c.ensureIdentity(directory); err != nil {
		return err
	}
	prepared, err := c.prepareClient(client)
	if err != nil {
		return err
	}
	defer prepared.cleanup()
	if err := c.enableSSHAgent(); err != nil {
		return err
	}
	backup, err := prepared.install(location)
	if backup != "" {
		fmt.Fprintln(c.output, "Backup do cliente SSH:", backup)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(c.output, "~/.ssh/config usa ~/.ssh/%s. A passphrase fica no agente SSH por 8 horas depois do primeiro uso.\n", c.keyName)
	return nil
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
