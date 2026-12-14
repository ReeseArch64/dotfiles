package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var gitPackages = []string{"git", "gnupg", "lazygit", "git-delta", "git-lfs", "neovim", "openssh"}

func runGitSetup(p profile, console sshConsole) error {
	homeprod := p.isHomeProdArch(systemOSID())
	if (!homeprod && p.sshKeyName() == "") || os.Geteuid() == 0 {
		return errors.New("configure o Git no Desktop, Laptop ou HomeProd Arch como usuário normal")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	if !filepath.IsAbs(home) || !filepath.IsAbs(config) {
		return errors.New("as pastas pessoal e de configuração precisam ter caminhos absolutos")
	}
	hostname, err := os.Hostname()
	if err != nil {
		return err
	}
	assets := filepath.Join(home, ".dotfiles", "cachyos", "git")
	if binary, err := os.Executable(); err == nil {
		local := filepath.Join(filepath.Dir(filepath.Dir(binary)), "cachyos", "git")
		if _, err := os.Stat(filepath.Join(local, ".gitconfig")); err == nil {
			assets = local
		}
	}

	console.home = home
	packages := gitPackages
	if !homeprod {
		packages = append(slices.Clone(packages), "git-ignore-bin")
	}
	fmt.Fprintln(console.output, "Instalar os pacotes do Git e aplicar a configuração global, com delta no Git e no lazygit.")
	fmt.Fprintln(console.output, "Pacotes:", strings.Join(packages, ", "))
	fmt.Fprintln(console.output, "Os arquivos substituídos recebem backup em", filepath.Join(backupRoot, "Git"))
	return configureGit(console, config, assets, hostname, homeprod, managedBackup("Git", console.commands.interactive))
}

func configureGit(console sshConsole, config, assets, hostname string, homeprod bool, location backupLocation) error {
	files, err := gitFiles(console.home, config, assets)
	if err != nil {
		return err
	}
	unlock, err := lockOperation(filepath.Join(console.home, "git"), "configuração do Git")
	if err != nil {
		return err
	}
	defer unlock()
	if err := console.ensurePackages(gitPackages...); err != nil {
		return err
	}
	installer := newPackageInstaller(&console)
	if !homeprod && !installer.installed("git-ignore-bin") {
		if err := installer.ensureYay(); err != nil {
			return err
		}
		if err := console.commands.interactive("yay", "-S", "--needed", "--", "git-ignore-bin"); err != nil {
			return err
		}
	}

	capture := console.commands.capture
	template := filepath.Join(assets, ".gitconfig")
	readConfig := func(path, key string) (string, error) {
		value, err := capture("", "git", "config", "--no-includes", "--file", path, "--get", key)
		return strings.TrimSpace(value), err
	}
	name, err := readConfig(template, "user.name")
	if err != nil {
		return err
	}
	email := personalEmail
	global := func(key string) string {
		value, _ := capture("", "git", "config", "--global", "--includes", "--get", key)
		return strings.TrimSpace(value)
	}
	if homeprod {
		if local := global("user.name"); local != "" {
			name = local
		}
		for _, i := range []int{0, 3} {
			if err := sshRegular(files[i].path, true); err != nil {
				return err
			}
			local, err := os.ReadFile(files[i].path)
			if err == nil {
				files[i].contents = local
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
	}
	for _, value := range []string{name, email, hostname} {
		if value == "" || strings.ContainsAny(value, "\r\n\x00<>()") {
			return errors.New("identidade Git inválida para a chave GPG")
		}
	}

	signingKey := global("user.signingkey")
	var format string
	if homeprod {
		format = global("gpg.format")
	}
	preserveSigner := homeprod && (signingKey != "" || (format != "" && format != "openpgp"))
	if !preserveSigner {
		signingKey, err = gitSigningKey(console, name, email, hostname, signingKey)
		if err != nil {
			return err
		}
	}
	staging, err := os.MkdirTemp("", "dotfiles-git-config-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	candidate := filepath.Join(staging, ".gitconfig")
	if err := os.WriteFile(candidate, files[0].contents, 0600); err != nil {
		return err
	}
	type setting struct{ key, value string }
	settings := []setting{{"user.email", email}}
	if signingKey != "" {
		settings = append(settings, setting{"user.signingkey", signingKey})
	}
	if homeprod {
		settings = append(settings, setting{"user.name", name})
		if preserveSigner && format != "" {
			settings = append(settings, setting{"gpg.format", format})
		} else if !preserveSigner {
			settings = append(settings, setting{"gpg.format", "openpgp"}, setting{"commit.gpgsign", "true"}, setting{"tag.gpgsign", "true"})
		}
	}
	for _, s := range settings {
		if _, err := capture("", "git", "config", "--file", candidate, "--replace-all", s.key, s.value); err != nil {
			return err
		}
	}
	files[0].contents, err = os.ReadFile(candidate)
	if err != nil {
		return err
	}
	backup, err := applyConfigFiles(files, location, "git")
	if backup != "" {
		fmt.Fprintln(console.output, "Backup do Git:", backup)
	}
	if err == nil {
		if preserveSigner {
			fmt.Fprintln(console.output, "Git configurado. A assinatura existente foi preservada.")
		} else {
			fmt.Fprintln(console.output, "Git configurado com a chave GPG", signingKey)
		}
	}
	return err
}

func gitFiles(home, config, assets string) ([]configFile, error) {
	var files []configFile
	// The lazygit config sits next to the Git assets and goes last, so the
	// indices of the Git files stay the same.
	for _, name := range []string{".gitconfig", ".gitattributes", ".gitignore", "config", "lazygit"} {
		source, destination, mode := filepath.Join(assets, name), filepath.Join(home, name), os.FileMode(0644)
		switch name {
		case "config":
			destination = filepath.Join(config, "git", name)
		case "lazygit":
			source = filepath.Join(filepath.Dir(assets), "lazygit", "config.yml")
			destination = filepath.Join(config, "lazygit", "config.yml")
		}
		if name == "config" || name == ".gitconfig" {
			mode = 0600
		}
		content, err := os.ReadFile(source)
		if err != nil {
			return nil, fmt.Errorf("ler arquivo Git do Dotfiles: %w", err)
		}
		files = append(files, configFile{destination, content, mode})
	}
	return files, nil
}
