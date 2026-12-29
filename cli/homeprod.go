package main

import (
	"errors"
	"os"
	"os/user"
)

func runHomeProdAction(device profile, args []string, console sshConsole) error {
	if device.prefix != "homeprod" {
		return errors.New("ação disponível apenas no perfil HomeProd")
	}
	osID := systemOSID()
	if len(args) == 1 {
		switch args[0] {
		case "packages", "user", "apply-user", "generate", "setup-fish", "setup-fastfetch", "terminal-tools", "setup-docker", "enable-docker", "apply-enable-docker", "setup-kuma", "setup-portainer", "setup-paperclip", "setup-obsidian-sync":
			if osID != "arch" {
				return errors.New("esta ação do HomeProd exige Arch Linux (ID=arch em /etc/os-release)")
			}
			switch args[0] {
			case "packages":
				return installHomeProdBase(&console, os.Geteuid() == 0)
			case "user":
				return configureVPSUser(&console, device.prefix)
			case "apply-user":
				return runHomeProdUserSetup(&console, osID)
			case "apply-enable-docker":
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
			default:
				return runHomeProdTools(&console, args[0])
			}
		}
	}
	if osID != "arch" && osID != "ubuntu" {
		return errors.New("SSH, firewall e swap do HomeProd exigem Arch Linux ou Ubuntu")
	}
	if len(args) == 2 {
		switch args[0] {
		case "save-backup":
			if args[1] != "Swap" {
				return errors.New("categoria de backup inválida para o HomeProd")
			}
			return writeServerBackup(args[1])
		case "prepare-ssh", "harden-ssh", "apply-firewall", "apply-swap":
			return runPrivilegedServerAction(device, osID, args[0], args[1])
		default:
			return errors.New("ação administrativa HomeProd inválida")
		}
	}
	if len(args) != 1 || args[0] != "ssh" && args[0] != "firewall" && args[0] != "swap" {
		return errors.New("ação HomeProd inválida")
	}
	if os.Geteuid() == 0 {
		return errors.New("execute a ação pelo menu HomeProd como usuário administrador sem sudo")
	}
	account, err := user.Current()
	if err != nil {
		return err
	}
	console.home = account.HomeDir
	switch args[0] {
	case "ssh":
		return configureServerSSH(&console, account.Username, device, osID)
	case "swap":
		return configureVPSSwap(&console, osID, device.prefix)
	default:
		return configureHomeProdFirewall(&console, os.Getenv("SSH_CONNECTION"), osID)
	}
}

func checkHomeProdSSHConfig(path string) error {
	return visitSSHConfig(path, func(fields []string) error {
		if fields[0] == "match" {
			return errors.New("blocos Match exigem revisão manual antes de publicar o SSH da VPS")
		}
		return nil
	})
}
