package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func vpsFirewallSession(connection string) (homelabConnection, error) {
	remote, err := parseHomelabConnection(connection)
	if err != nil {
		return remote, err
	}
	if remote.port == "" {
		return remote, errors.New("execute o firewall a partir de uma sessão SSH na VPS")
	}
	port, _ := strconv.Atoi(remote.port)
	remote.port = strconv.Itoa(port)
	return remote, nil
}

func configureHomeProdFirewall(c *sshConsole, connection, osID string) error {
	return configureVPSFirewall(c, connection, osID, "homeprod")
}

func configureVPSFirewall(c *sshConsole, connection, osID, profileID string) error {
	remote, err := vpsFirewallSession(connection)
	if err != nil {
		return err
	}
	fmt.Fprintf(c.output, "O UFW vai liberar apenas SSH (%s/TCP) de qualquer origem em IPv4 e IPv6. As outras regras de entrada e as regras de encaminhamento do UFW serão removidas. Regras de saída existentes serão preservadas.\n", remote.port)
	fmt.Fprintln(c.output, "Confira separadamente o firewall do provedor, regras manuais e portas publicadas por contêineres.")
	fmt.Fprintln(c.output, "Mantenha esta sessão aberta e o console do provedor disponível. Teste uma nova conexão SSH após aplicar.")
	if err := c.confirm("Aplicar a política de firewall da VPS? Outros serviços, inclusive HTTP e HTTPS, podem ficar inacessíveis."); err != nil {
		return err
	}
	if err := c.ensureServerPackages(osID, "ufw", "ufw"); err != nil {
		return err
	}
	return c.serverPrivileged(profileID, "apply-firewall")
}

func applyVPSFirewall(ctx context.Context, username, connection string) error {
	remote, err := vpsFirewallSession(connection)
	if err != nil {
		return err
	}
	const sshConfig = "/etc/ssh/sshd_config"
	if err := checkHomeProdSSHConfig(sshConfig); err != nil {
		return err
	}
	commands := sshCommandsWithContext(ctx)
	if _, err := commands.capture("", "sshd", "-t"); err != nil {
		return err
	}
	effective, err := dumpSSHConfig(commands, []string{"sshd"})
	if err != nil {
		return err
	}
	if err := verifyServerSSH(effective, username); err != nil {
		return fmt.Errorf("configure primeiro o SSH por chave na VPS: %w", err)
	}
	// SSH_CONNECTION informa a porta em uso inclusive quando ssh.socket a define.
	if !probeSSHAddress(remote.server, remote.port) {
		return fmt.Errorf("o endereço e a porta %s da sessão não responderam como SSH local", remote.port)
	}
	f := firewall{"/etc/ufw", "/etc/default/ufw", commands, systemSSHCommands()}
	if err := f.applyHomeProd(remote.port); err != nil {
		return err
	}
	fmt.Printf("UFW ativo. Apenas %s/TCP (SSH) liberada para entrada pelas regras do UFW. Teste outra conexão antes de encerrar esta sessão.\n", remote.port)
	return nil
}

// A numeração do UFW percorre primeiro os tuples IPv4, depois os IPv6.
func homeProdRuleRemovals(files []ufwFile, port string) ([]int, error) {
	var remove []int
	index := 0
	for _, file := range files {
		any := "0.0.0.0/0"
		if filepath.Base(file.path) == "user6.rules" {
			any = "::/0"
		}
		sshAllowed := false
		for line := range strings.SplitSeq(string(file.data), "\n") {
			tuple, ok := strings.CutPrefix(line, "### tuple ### ")
			if !ok {
				continue
			}
			rule, _, _ := strings.Cut(tuple, " comment=")
			fields := strings.Fields(rule)
			if len(fields) < 6 || len(fields) > 9 {
				return nil, fmt.Errorf("regra UFW não reconhecida em %s", file.path)
			}
			index++
			direction := "in"
			if len(fields)%2 != 0 {
				direction = fields[len(fields)-1]
			}
			if !strings.HasPrefix(fields[0], "route:") && (direction == "out" || strings.HasPrefix(direction, "out_")) {
				continue
			}
			if !sshAllowed && len(fields) <= 7 && direction == "in" &&
				fields[0] == "allow" && fields[1] == "tcp" && fields[2] == port &&
				fields[3] == any && fields[4] == "any" && fields[5] == any {
				sshAllowed = true
				continue
			}
			remove = append(remove, index)
		}
		if !sshAllowed {
			return nil, fmt.Errorf("não foi possível confirmar a regra SSH para %s antes de fechar outras portas", any)
		}
	}
	return remove, nil
}

func (f firewall) applyHomeProd(port string) error {
	files, err := f.snapshot()
	if err != nil {
		return err
	}
	if ufwSetting(files[0].data, "IPV6") != "yes" {
		return errors.New("habilite IPV6=yes em /etc/default/ufw para aplicar o firewall da VPS em IPv4 e IPv6")
	}
	run := func(args ...string) error {
		_, err := f.commands.capture("", args...)
		return err
	}
	readRules := func() ([]int, error) {
		var rules []ufwFile
		for _, file := range files[2:] {
			data, err := os.ReadFile(file.path)
			if err != nil {
				return nil, err
			}
			file.data = data
			rules = append(rules, file)
		}
		return homeProdRuleRemovals(rules, port)
	}
	return f.applyWithRollback(files, func() error {
		if err := run("ufw", "allow", port+"/tcp"); err != nil {
			return err
		}
		remove, err := readRules()
		if err != nil {
			return err
		}
		for i := len(remove) - 1; i >= 0; i-- {
			if err := run("ufw", "--force", "delete", strconv.Itoa(remove[i])); err != nil {
				return err
			}
		}
		if remaining, err := readRules(); err != nil {
			return err
		} else if len(remaining) != 0 {
			return errors.New("o UFW ainda tem regras de entrada ou encaminhamento além do SSH")
		}
		for _, args := range [][]string{
			{"ufw", "default", "deny", "incoming"},
			{"ufw", "default", "deny", "routed"},
			{"ufw", "default", "allow", "outgoing"},
			{"ufw", "--force", "enable"},
			{"systemctl", "enable", "--now", "ufw.service"},
			{"systemctl", "is-active", "--quiet", "ufw.service"},
		} {
			if err := run(args...); err != nil {
				return err
			}
		}
		return nil
	})
}
