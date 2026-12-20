package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var misePackages = []string{
	"base-devel", "curl", "git", "re2c",
	"unzip", "zip", "xz", "glu", // Flutter's Linux prerequisites not guaranteed on a minimal Arch install.
	"openssl", "bzip2", "zlib", "readline", "libyaml", "libffi", "sqlite", "tk",
	"libxml2", "libxslt", "libzip", "oniguruma", "icu", "gmp", "libsodium",
	"libpng", "libjpeg-turbo", "freetype2", "libwebp", "libsecret",
}

func runMiseSetup(p profile, console sshConsole) error {
	if (p.sshKeyName() == "" && !p.isArchVPS(systemOSID())) || os.Geteuid() == 0 {
		return errors.New("configure o Mise no Desktop, Laptop ou HomeProd Arch como usuário normal")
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
	console.home = home
	source := cachyosAsset(home, "mise", "mise.toml")
	destination := filepath.Join(config, "mise", "config.toml")
	location := managedBackup("Mise", console.commands.interactive)
	fmt.Fprintln(console.output, "Instalar o Mise e os pacotes necessários para as ferramentas, incluindo a compilação do PHP.")
	fmt.Fprintln(console.output, "Aplicar", destination, "e executar mise install.")
	fmt.Fprintln(console.output, "A configuração anterior recebe backup em", location.path)
	packages := misePackages
	if p.prefix == "homeoffice" {
		source = dotfilesAsset(home, "arch", "homeoffice", "mise", "mise.toml")
		packages = homeOfficeMisePackages
	}
	var skipped map[string]bool
	if p.prefix == "laptop" {
		skipped = laptopSkippedMiseTools
		fmt.Fprintln(console.output, "No Laptop, a configuração deixa de fora AWS, Google Cloud, Azure, Heroku, Render, Maple, Firebase, EAS, Copilot e Gemini.")
	}
	return configureMise(console, source, destination, location, exec.LookPath, skipped, packages...)
}

// withoutMiseTools drops the [tools] entries named in skipped. The Dotfiles
// mise.toml keeps one tool per line, so a line is removed by its key.
func withoutMiseTools(contents []byte, skipped map[string]bool) ([]byte, error) {
	if len(skipped) == 0 {
		return contents, nil
	}
	lines := strings.SplitAfter(string(contents), "\n")
	kept := lines[:0]
	found := map[string]bool{}
	for _, line := range lines {
		key, _, ok := strings.Cut(line, "=")
		if name := strings.Trim(strings.TrimSpace(key), `"`); ok && skipped[name] {
			found[name] = true
			continue
		}
		kept = append(kept, line)
	}
	for name := range skipped {
		if !found[name] {
			return nil, fmt.Errorf("mise.toml do Dotfiles não declara %s", name)
		}
	}
	return []byte(strings.Join(kept, "")), nil
}

func configureMise(console sshConsole, source, destination string, location backupLocation, lookup func(string) (string, error), skipped map[string]bool, packages ...string) error {
	contents, err := os.ReadFile(source)
	if err != nil {
		return fmt.Errorf("ler mise.toml do Dotfiles: %w", err)
	}
	if contents, err = withoutMiseTools(contents, skipped); err != nil {
		return err
	}
	unlock, err := lockOperation(filepath.Join(console.home, "mise"), "configuração do Mise")
	if err != nil {
		return err
	}
	defer unlock()
	if len(packages) == 0 {
		packages = misePackages
	}
	mise, err := ensureMise(&console, lookup, packages...)
	if err != nil {
		return fmt.Errorf("instalar pacotes do Mise: %w", err)
	}
	backup, err := applyConfigFiles([]configFile{{destination, contents, 0600}}, location, "mise")
	if backup != "" {
		fmt.Fprintln(console.output, "Backup do Mise:", backup)
	}
	if err != nil {
		return err
	}
	if err := console.commands.interactive(mise, "trust", destination); err != nil {
		return fmt.Errorf("confiar na configuração do Mise: %w", err)
	}
	if err := console.commands.interactive("env", "MISE_GLOBAL_CONFIG_FILE="+destination, mise, "--cd", "/", "install"); err != nil {
		return fmt.Errorf("executar mise install: %w", err)
	}
	return nil
}
