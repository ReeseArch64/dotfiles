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
		case "packages", "user", "apply-user", "generate", "setup-fish", "setup-fastfetch", "terminal-tools", "setup-docker":
			if osID != "arch" {
				return errors.New("esta ação do HomeProd exige Arch Linux (ID=arch em /etc/os-release)")
			}
			switch args[0] {
			case "packages":
				return installHomeProdBase(&console, os.Geteuid() == 0)
			case "user":
				return configureHomeProdUser(&console)
			case "apply-user":
				return runHomeProdUserSetup(&console)
			default:
				return runHomeProdTools(&console, args[0])
			}
		}
	}
	if len(args) == 2 {
		switch args[0] {
		case "prepare-ssh", "harden-ssh", "apply-firewall":
		default:
			return errors.New("ação administrativa HomeProd inválida")
		}
	} else if len(args) != 1 || args[0] != "ssh" && args[0] != "firewall" {
		return errors.New("ação HomeProd inválida")
	}
	if osID != "arch" && osID != "ubuntu" {
		return errors.New("SSH e firewall do HomeProd exigem Arch Linux ou Ubuntu")
	}
	if len(args) == 2 {
		return runPrivilegedServerAction(device, osID, args[0], args[1])
	}
	if os.Geteuid() == 0 {
		return errors.New("execute a ação pelo menu HomeProd como usuário administrador sem sudo")
	}
	account, err := user.Current()
	if err != nil {
		return err
	}
	console.home = account.HomeDir
	if args[0] == "ssh" {
		return configureServerSSH(&console, account.Username, device, osID)
	}
	return configureHomeProdFirewall(&console, os.Getenv("SSH_CONNECTION"), osID)
}

func checkHomeProdSSHConfig(path string) error {
	return visitSSHConfig(path, func(fields []string) error {
		if fields[0] == "match" {
			return errors.New("blocos Match exigem revisão manual antes de publicar o SSH da VPS")
		}
		return nil
	})
}
