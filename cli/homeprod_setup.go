package main

import (
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

const (
	homeProdAdmin    = "alsgy"
	homeProdSudoRule = homeProdAdmin + " ALL=(ALL:ALL) PASSWD: ALL\n"
)

var homeProdBasePackages = []string{"base-devel", "curl", "wget", "git", "sudo"}

// homeProdBrowserPackages are the libraries and fonts a headless Chrome needs
// on a minimal VPS. Agents such as the Pi open apps in a browser through
// agent-browser or Playwright, whose Chrome does not bundle them. Without
// fonts, pages render with no text.
var homeProdBrowserPackages = []string{
	"nss", "nspr", "at-spi2-core", "libcups", "libxkbcommon", "alsa-lib",
	"libxcomposite", "libxdamage", "libxfixes", "libxrandr", "libxtst",
	"ttf-liberation", "noto-fonts", "noto-fonts-emoji",
}

func installHomeProdBase(c *sshConsole, root bool) error {
	return installArchBase(c, root, homeProdBasePackages, homeProdBrowserPackages...)
}

// installArchBase upgrades a new Arch VPS and installs its base packages.
// Only servers that test apps in a headless browser pass the browser packages.
func installArchBase(c *sshConsole, root bool, base []string, browser ...string) error {
	fmt.Fprintln(c.output, "Atualizar o Arch Linux e instalar:", strings.Join(base, ", "))
	if len(browser) > 0 {
		fmt.Fprintln(c.output, "Bibliotecas e fontes do navegador headless:", strings.Join(browser, ", "))
	}
	if err := c.confirm("Atualizar o sistema e instalar os pacotes básicos da VPS?"); err != nil {
		return err
	}
	return installArchPackages(c.commands, root, slices.Concat(base, browser)...)
}

func installArchPackages(commands sshCommands, root bool, packages ...string) error {
	// Arch não suporta atualizar os índices sem também atualizar o sistema.
	args := append([]string{"pacman", "-Syu", "--needed", "--"}, packages...)
	if !root {
		args = slices.Insert(args, 0, "sudo", "--")
	}
	return commands.interactive(args...)
}

func configureVPSUser(c *sshConsole, profileID string) error {
	fmt.Fprintln(c.output, "Criar ou reaproveitar alsgy, definir a senha pelo passwd no terminal e liberar sudo com senha. A conta root não será alterada.")
	if err := c.confirm("Configurar alsgy? Se a conta existir, a senha será redefinida."); err != nil {
		return err
	}
	if os.Geteuid() == 0 {
		return runHomeProdUserSetup(c, systemOSID())
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	return c.commands.interactive("sudo", "--", executable, "--"+profileID, "apply-user")
}

func runHomeProdUserSetup(c *sshConsole, osID string) error {
	if os.Geteuid() != 0 {
		return errors.New("configure alsgy a partir do root ou de um administrador com sudo")
	}
	unlock, err := lockOperation("system-homeprod-user", "usuário alsgy")
	if err != nil {
		return err
	}
	defer unlock()
	return setupHomeProdUser(c, osID, "/etc/sudoers.d", user.Lookup)
}

func setupHomeProdUser(c *sshConsole, osID, sudoersDir string, lookup func(string) (*user.User, error)) error {
	account, err := lookup(homeProdAdmin)
	var unknown user.UnknownUserError
	if err != nil && !errors.As(err, &unknown) {
		return err
	}
	if account != nil {
		uid, err := strconv.ParseUint(account.Uid, 10, 32)
		if err != nil || uid < 1000 || uid == 65534 {
			return errors.New("alsgy já existe com UID de sistema; revise a conta manualmente")
		}
	}
	if err := ensureSudoAsRoot(c, osID); err != nil {
		return err
	}
	target, exists, err := checkHomeProdSudoers(sudoersDir)
	if err != nil {
		return err
	}
	if _, err := c.commands.capture("", "visudo", "-c"); err != nil {
		return fmt.Errorf("sudoers existente não passou na validação: %w", err)
	}
	if account == nil {
		if err := c.commands.interactive("useradd", "--create-home", "--user-group", "--home-dir", "/home/alsgy", "--shell", "/bin/bash", "--", homeProdAdmin); err != nil {
			return fmt.Errorf("criar alsgy: %w", err)
		}
	}
	if err := c.commands.interactive("passwd", "--", homeProdAdmin); err != nil {
		return fmt.Errorf("senha não concluída; a conta pode já existir e nenhuma regra sudo foi adicionada: %w", err)
	}
	if err := installHomeProdSudoers(target, exists, c.commands); err != nil {
		return fmt.Errorf("a senha foi definida, mas não foi possível confirmar o sudo de alsgy: %w", err)
	}
	fmt.Fprintln(c.output, "Usuário alsgy configurado. Abra uma sessão como alsgy e teste sudo -v antes de sair do root.")
	return nil
}

// ensureSudoAsRoot runs as root, where sudo itself may still be missing.
func ensureSudoAsRoot(c *sshConsole, osID string) error {
	if osID == "ubuntu" {
		status, err := c.commands.capture("", "dpkg-query", "--show", "--showformat=${Status}", "--", "sudo")
		if err == nil && strings.HasSuffix(strings.TrimSpace(status), " ok installed") {
			return nil
		}
		if err := c.commands.interactive("apt-get", "update"); err != nil {
			return err
		}
		return c.commands.interactive("apt-get", "install", "--yes", "--", "sudo")
	}
	if _, err := c.commands.capture("", "pacman", "-Q", "--", "sudo"); err != nil {
		return installArchPackages(c.commands, true, "sudo")
	}
	return nil
}

func checkHomeProdSudoers(directory string) (target string, exists bool, err error) {
	if err := os.Mkdir(directory, 0750); err != nil && !errors.Is(err, os.ErrExist) {
		return "", false, err
	}
	info, err := os.Lstat(directory)
	if err != nil {
		return "", false, err
	}
	if !info.IsDir() || info.Mode().Perm()&0022 != 0 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return "", false, fmt.Errorf("diretório sudoers inseguro: %s", directory)
	}
	target = filepath.Join(directory, "90-dotfiles-alsgy")
	info, err = os.Lstat(target)
	if errors.Is(err, os.ErrNotExist) {
		return target, false, nil
	}
	if err != nil {
		return "", false, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0440 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return "", false, fmt.Errorf("regra sudoers existente não será sobrescrita: %s", target)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		return "", false, err
	}
	if string(data) != homeProdSudoRule {
		return "", false, fmt.Errorf("regra sudoers existente não será sobrescrita: %s", target)
	}
	return target, true, nil
}

func installHomeProdSudoers(target string, exists bool, commands sshCommands) (result error) {
	if !exists {
		file, err := os.CreateTemp(filepath.Dir(target), ".dotfiles-sudoers-*")
		if err != nil {
			return err
		}
		defer os.Remove(file.Name())
		_, writeErr := file.WriteString(homeProdSudoRule)
		if err := errors.Join(writeErr, file.Chmod(0440), file.Close()); err != nil {
			return err
		}
		if _, err := commands.capture("", "visudo", "-c", "-f", file.Name()); err != nil {
			return err
		}
		if err := os.Link(file.Name(), target); err != nil {
			return err
		}
		defer func() {
			if result != nil {
				result = errors.Join(result, os.Remove(target))
			}
		}()
	}
	if _, err := commands.capture("", "visudo", "-c"); err != nil {
		return err
	}
	// Ask sudo itself whether the rule applies. The files listed by visudo -c
	// are not reliable: sudo-rs, the Ubuntu default since 25.10, names only
	// /etc/sudoers. A new alsgy has no other rule that could allow the command.
	if _, err := commands.capture("", "sudo", "-n", "-l", "-U", homeProdAdmin, "--", "/usr/bin/true"); err != nil {
		return fmt.Errorf("o sudo não aplicou %s; revise o @includedir em /etc/sudoers: %w", target, err)
	}
	return nil
}
