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
	if len(args) == 2 {
		switch args[0] {
		case "prepare-ssh", "harden-ssh", "apply-firewall":
		default:
			return errors.New("ação administrativa HomeProd inválida")
		}
	} else if len(args) != 1 || args[0] != "ssh" && args[0] != "firewall" {
		return errors.New("ação HomeProd inválida")
	}
	if systemOSID() != "ubuntu" {
		return errors.New("as ações do HomeProd exigem Ubuntu (ID=ubuntu em /etc/os-release)")
	}
	if len(args) == 2 {
		return runPrivilegedUbuntuServer(device, args[0], args[1])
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
		return configureUbuntuServerSSH(&console, account.Username, device)
	}
	return configureHomeProdFirewall(&console, os.Getenv("SSH_CONNECTION"))
}

func checkHomeProdSSHConfig(path string) error {
	return visitSSHConfig(path, func(fields []string) error {
		if fields[0] == "match" {
			return errors.New("blocos Match exigem revisão manual antes de publicar o SSH da VPS")
		}
		return nil
	})
}
