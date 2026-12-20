package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// Direct commands run a menu action without opening the TUI, which redraws
// poorly over high-latency SSH. They come from the same menu tree, so a
// command exists exactly where its menu item would be shown.

// commandVerbs may precede a command name: "dotfiles install pi" equals
// "dotfiles pi".
var commandVerbs = map[string]bool{"install": true, "setup": true, "configure": true, "run": true}

var commandNameOverrides = map[string]string{
	"configure":       "ssh",
	"generate":        "ssh-key",
	"add":             "keys add",
	"list":            "keys list",
	"remove":          "keys remove",
	"setup-pi-agent":  "pi",
	"setup-distrobox": "sandbox",
	"essential-tools": "essentials",
	"homeprod-user":   "user",
}

type directCommand struct {
	name, title, path string
	item              menuItem
	parent            screen
}

func commandName(action string) string {
	if name, ok := commandNameOverrides[action]; ok {
		return name
	}
	if name, ok := strings.CutPrefix(action, "mise-login-"); ok {
		return "login " + name
	}
	for _, prefix := range []string{"homeprod-", "homelab-", "homeploy-", "setup-", "install-"} {
		if name, ok := strings.CutPrefix(action, prefix); ok {
			return strings.TrimSuffix(name, "-launcher")
		}
	}
	return action
}

// directCommands lists the actions this device's menu offers, in menu order.
func (m model) directCommands() []directCommand {
	var commands []directCommand
	seen := map[screen]bool{}
	var walk func(page screen, path []string)
	walk = func(page screen, path []string) {
		if seen[page] {
			return
		}
		seen[page] = true
		for _, item := range screenItems(page, m.profile) {
			if item.quit || !m.menuItemAvailable(item) {
				continue
			}
			if item.action == "" {
				walk(item.goTo, append(append([]string(nil), path...), screenTitle(item.goTo)))
				continue
			}
			title, group := item.title, path
			if _, login := miseLoginForScreen(page); login {
				title, group = "Login: "+screenTitle(page), path[:len(path)-1]
			}
			commands = append(commands, directCommand{commandName(item.action), title, strings.Join(group, " → "), item, page})
		}
	}
	walk(screenMain, nil)
	return commands
}

// commandBlock checks the same requirements the menu checks before it
// enables an item, but synchronously.
func (m model) commandBlock(command directCommand) string {
	m.screen = command.parent
	if m.profile.sshKeyName() != "" || m.profile.isServer() {
		m.status = readNetworkStatus(m.profile, m.osID)
	}
	if command.parent == screenDocker {
		m.docker = readDockerStatus(m.profile.isArchVPS(m.osID))
	}
	m.statusRequest = 1
	m.dependency = dependencyResult{request: 1}
	if check := dependencyCheck(command.parent); check != nil {
		m.dependency.block = check()
	}
	return m.dependencyBlock(command.item)
}

func isCommandHelp(arg string) bool {
	switch arg {
	case "help", "list", "-h", "--help":
		return true
	}
	return false
}

// directCommandAction returns nil when args are not a direct command, so the
// caller can fall back to the internal flags or the menu.
func directCommandAction(m model, args []string) func(io.Writer, sshConsole) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") && !isCommandHelp(args[0]) {
		return nil
	}
	if len(args) == 1 && isCommandHelp(args[0]) {
		return func(w io.Writer, _ sshConsole) error { return printDirectCommands(w, m, "") }
	}
	words := args
	if commandVerbs[words[0]] && len(words) > 1 {
		words = words[1:]
	}
	name := strings.Join(words, " ")
	return func(w io.Writer, console sshConsole) error {
		commands := m.directCommands()
		for _, command := range commands {
			if command.name != name {
				continue
			}
			if reason := m.commandBlock(command); reason != "" {
				return fmt.Errorf("%s: %s", command.title, reason)
			}
			action := consoleActionForArgs(actionArgs(m.profile.menuAction(command.item.action)))
			if action == nil {
				return fmt.Errorf("%s: ação indisponível", command.title)
			}
			fmt.Fprintf(w, "%s (%s)\n", command.title, command.path)
			return action(m.profile, console)
		}
		for _, command := range commands {
			if strings.HasPrefix(command.name, name+" ") {
				return printDirectCommands(w, m, name+" ")
			}
		}
		if commandKnown(name) {
			return fmt.Errorf("o comando %q não está disponível neste dispositivo; veja dotfiles list", name)
		}
		return fmt.Errorf("comando desconhecido: %q; veja dotfiles list", name)
	}
}

// commandKnown reports whether name belongs to any profile's menu.
func commandKnown(name string) bool {
	for _, hostname := range []string{"desktop", "laptop", "homeprod", "homelab", "homeploy", "homeoffice"} {
		for _, osID := range []string{"cachyos", "omarchy", "arch", "ubuntu"} {
			for _, command := range newMenuForOS(hostname, osID).directCommands() {
				if command.name == name {
					return true
				}
			}
		}
	}
	return false
}

func printDirectCommands(w io.Writer, m model, prefix string) error {
	commands := m.directCommands()
	if len(commands) == 0 {
		return errors.New("este dispositivo não tem ações disponíveis")
	}
	fmt.Fprintf(w, "%s · %s\n\nUso: dotfiles [install|setup|configure] <comando>. Sem argumentos, abre o menu.\n", m.profile.name, m.profile.environment)
	width := 0
	for _, command := range commands {
		width = max(width, len(command.name))
	}
	var groups []string
	byGroup := map[string][]directCommand{}
	for _, command := range commands {
		if !strings.HasPrefix(command.name, prefix) {
			continue
		}
		if _, ok := byGroup[command.path]; !ok {
			groups = append(groups, command.path)
		}
		byGroup[command.path] = append(byGroup[command.path], command)
	}
	for _, group := range groups {
		fmt.Fprintf(w, "\n%s\n", group)
		for _, command := range byGroup[group] {
			fmt.Fprintf(w, "  %-*s  %s\n", width, command.name, command.title)
		}
	}
	return nil
}
