package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	obsidianSyncNode    = "node@26.13.1"
	obsidianSyncVersion = "0.0.14"
	obsidianSyncPrefix  = ".local/opt/obsidian-headless"
	obsidianSyncBinary  = obsidianSyncPrefix + "/node_modules/.bin/ob"
	obsidianSyncVault   = "vaults/obsidian"
	obsidianSyncService = "obsidian-sync.service"
)

//go:embed assets/obsidian-sync.service
var obsidianSyncUnit string

func setupHomeProdObsidianSync(c *sshConsole, username string) error {
	config, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(config) {
		return errors.New("não foi possível localizar a configuração do usuário")
	}
	vault := filepath.Join(c.home, obsidianSyncVault)
	fmt.Fprintln(c.output, "Vault local:", vault, "(novos vínculos usam sincronização nos dois sentidos)")
	fmt.Fprintln(c.output, "Se a pasta ainda não estiver vinculada, o próprio cliente pedirá o login e a senha do vault no terminal. O systemd poderá pedir sudo para iniciar após o boot.")
	if err := c.confirm("Configurar a sincronização contínua do Obsidian?"); err != nil {
		return err
	}
	unlock, err := lockOperation(vault, "Obsidian Sync")
	if err != nil {
		return err
	}
	defer unlock()
	mise, err := ensureMise(c, exec.LookPath)
	if err != nil {
		return err
	}
	return configureHomeProdObsidianSync(c, mise, username, config)
}

func configureHomeProdObsidianSync(c *sshConsole, mise, username, config string) error {
	// Do not interpolate quoting, systemd specifiers or environment expansions.
	if !filepath.IsAbs(mise) || strings.IndexFunc(mise, func(r rune) bool {
		return !strings.ContainsRune("/._-0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ", r)
	}) >= 0 {
		return errors.New("caminho do executável do Mise inválido para a unidade systemd")
	}
	unit := strings.NewReplacer("@MISE@", mise, "@NODE@", obsidianSyncNode, "@OB@", obsidianSyncBinary, "@VAULT@", obsidianSyncVault).Replace(obsidianSyncUnit)
	unitPath := filepath.Join(config, "systemd", "user", obsidianSyncService)
	if err := sshRegular(unitPath, true); err != nil {
		return err
	}
	current, err := os.ReadFile(unitPath)
	if err == nil && string(current) != unit {
		return fmt.Errorf("já existe uma unidade diferente em %s; não foi sobrescrita", unitPath)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := installObsidianSyncClient(c, mise); err != nil {
		return err
	}
	if err := linkObsidianSyncVault(c, mise); err != nil {
		return err
	}
	if current == nil {
		dir := filepath.Dir(unitPath)
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		staged, err := os.MkdirTemp(dir, ".obsidian-sync-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(staged)
		file := filepath.Join(staged, obsidianSyncService)
		if err := os.WriteFile(file, []byte(unit), 0644); err != nil {
			return err
		}
		if _, err := c.commands.capture("", "systemd-analyze", "--user", "verify", file); err != nil {
			return fmt.Errorf("validar unidade do Obsidian Sync: %w", err)
		}
		// Publish only if the destination is still absent.
		if err := os.Link(file, unitPath); err != nil {
			return err
		}
	}
	for _, args := range [][]string{{"daemon-reload"}, {"enable", "--now", obsidianSyncService}, {"is-active", "--quiet", obsidianSyncService}} {
		if _, err := c.commands.capture("", append([]string{"systemctl", "--user"}, args...)...); err != nil {
			return fmt.Errorf("ativar serviço contínuo do Obsidian Sync: %w", err)
		}
	}
	if err := enableObsidianSyncLinger(c, username); err != nil {
		return fmt.Errorf("o serviço foi iniciado, mas pode parar ao sair do SSH; habilite sudo loginctl enable-linger para seu usuário: %w", err)
	}
	fmt.Fprintln(c.output, "Obsidian Sync instalado e iniciado. O serviço fica ativo sem sessão SSH e inicia no boot.")
	return nil
}

func obsidianCommand(mise string, args ...string) []string {
	return append([]string{mise, "--cd", "/", "exec", obsidianSyncNode, "--"}, args...)
}

func installObsidianSyncClient(c *sshConsole, mise string) error {
	probe := func() error {
		ob := filepath.Join(c.home, obsidianSyncBinary)
		version, err := c.commands.capture("", obsidianCommand(mise, ob, "--version")...)
		if err != nil || strings.TrimSpace(version) != obsidianSyncVersion {
			return errors.New("versão esperada do Obsidian Headless indisponível")
		}
		sqlite := filepath.Join(c.home, obsidianSyncPrefix, "node_modules", "better-sqlite3")
		const check = `const db = new (require(process.argv[1]))(':memory:'); db.prepare('SELECT 1').get(); db.close();`
		_, err = c.commands.capture("", obsidianCommand(mise, "node", "-e", check, sqlite)...)
		return err
	}
	if err := c.commands.interactive(mise, "--cd", "/", "install", obsidianSyncNode); err != nil {
		return fmt.Errorf("provisionar Node para o Obsidian: %w", err)
	}
	if probe() == nil {
		return nil
	}
	if err := c.ensurePackages("base-devel", "python"); err != nil {
		return err
	}
	prefix := filepath.Join(c.home, obsidianSyncPrefix)
	if err := c.commands.interactive(obsidianCommand(mise, "npm", "install", "--prefix", prefix,
		"--ignore-scripts=false", "--no-audit", "--no-fund", "obsidian-headless@"+obsidianSyncVersion)...); err != nil {
		return fmt.Errorf("instalar Obsidian Headless pelo npm: %w", err)
	}
	if probe() == nil {
		return nil
	}
	// npm install can leave a previously installed package without rebuilding its addon.
	if err := c.commands.interactive(obsidianCommand(mise, "npm", "rebuild", "--prefix", prefix,
		"--ignore-scripts=false", "better-sqlite3")...); err != nil {
		return fmt.Errorf("recompilar SQLite para o Obsidian Headless: %w", err)
	}
	if err := probe(); err != nil {
		return fmt.Errorf("validar Obsidian Headless e SQLite: %w", err)
	}
	return nil
}

func linkObsidianSyncVault(c *sshConsole, mise string) error {
	vault := filepath.Join(c.home, obsidianSyncVault)
	ob := filepath.Join(c.home, obsidianSyncBinary)
	output, err := c.commands.capture("", obsidianCommand(mise, ob, "sync-list-local", "--json")...)
	var configured struct {
		Vaults []struct{ Path string } `json:"vaults"`
	}
	if err != nil || json.Unmarshal([]byte(output), &configured) != nil || configured.Vaults == nil {
		return errors.New("não foi possível verificar os vaults locais; nenhum vínculo foi alterado")
	}
	if err := os.MkdirAll(vault, 0700); err != nil {
		return err
	}
	if err := sdkRealDirectoryPath(vault); err != nil {
		return err
	}
	for _, local := range configured.Vaults {
		if filepath.Clean(local.Path) == vault {
			return nil
		}
	}
	if err := c.commands.interactive(obsidianCommand(mise, ob, "login")...); err != nil {
		return fmt.Errorf("login do Obsidian não concluído: %w", err)
	}
	remote, err := c.commands.capture("", obsidianCommand(mise, ob, "sync-list-remote")...)
	if err != nil {
		return errors.New("não foi possível listar os vaults remotos")
	}
	fmt.Fprintln(c.output, strings.TrimSpace(remote))
	name, err := c.prompt("Nome ou ID do vault remoto: ")
	if err != nil {
		return err
	}
	if name = strings.TrimSpace(name); name == "" {
		return errors.New("informe o nome ou ID do vault")
	}
	if err := c.commands.interactive(obsidianCommand(mise, ob, "sync-setup", "--vault="+name, "--path", vault)...); err != nil {
		return fmt.Errorf("vincular o vault: %w", err)
	}
	status, err := c.commands.capture("", obsidianCommand(mise, ob, "sync-status", "--path", vault, "--json")...)
	var linked struct{ VaultPath string }
	if err != nil || json.Unmarshal([]byte(status), &linked) != nil || filepath.Clean(linked.VaultPath) != vault {
		return errors.New("não foi possível confirmar o vínculo do vault")
	}
	return nil
}

func enableObsidianSyncLinger(c *sshConsole, username string) error {
	show := func() bool {
		state, err := c.commands.capture("", "loginctl", "show-user", "--property=Linger", "--value", "--", username)
		return err == nil && strings.TrimSpace(state) == "yes"
	}
	if show() {
		return nil
	}
	args := []string{"/usr/bin/loginctl", "enable-linger", "--", username}
	if _, err := c.commands.capture("", args...); err != nil {
		if err := c.commands.interactive(append([]string{"sudo", "--"}, args...)...); err != nil {
			return err
		}
	}
	if !show() {
		return errors.New("loginctl não confirmou Linger=yes")
	}
	return nil
}
