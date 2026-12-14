package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Firefox reads system-wide policies from this file on Linux.
var firefoxPolicyFile = "/etc/firefox/policies/policies.json"

// xdg-settings reads the handler back after setting it. With a desktop name
// such as Hyprland it reads the desktop-specific mimeapps list, which Omarchy
// points at omarchy-browser.desktop, so the check fails with exit status 4.
// An empty XDG_CURRENT_DESKTOP keeps both the write and the check in
// mimeapps.list, as omarchy-default-browser does.
func setFirefoxDefault(commands sshCommands, output io.Writer) error {
	if err := commands.interactive("env", "-u", "BROWSER", "XDG_CURRENT_DESKTOP=", "xdg-settings", "set", "default-web-browser", "firefox.desktop"); err != nil {
		return fmt.Errorf("definir o Firefox como navegador padrão: %w", err)
	}
	// Omarchy opens links through omarchy-browser.desktop, which hands them to
	// the default browser. Firefox only sees that handler and keeps asking to
	// become the default, so its check is turned off by policy.
	handler, err := commands.capture("", "xdg-mime", "query", "default", "x-scheme-handler/https")
	handler = strings.TrimSpace(handler)
	if err != nil || handler == "" || handler == "firefox.desktop" {
		return nil
	}
	return disableFirefoxDefaultCheck(commands, output, firefoxPolicyFile, handler)
}

func disableFirefoxDefaultCheck(commands sshCommands, output io.Writer, path, handler string) error {
	document := map[string]any{}
	data, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(data, &document); err != nil {
			return fmt.Errorf("ler as políticas do Firefox em %s: %w", path, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	policies, ok := document["policies"].(map[string]any)
	if !ok {
		if document["policies"] != nil {
			return fmt.Errorf("%s tem um campo policies inválido", path)
		}
		policies = map[string]any{}
	}
	if policies["DontCheckDefaultBrowser"] == true {
		return nil
	}
	policies["DontCheckDefaultBrowser"] = true
	document["policies"] = policies
	contents, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return err
	}
	staging, err := os.MkdirTemp("", "dotfiles-firefox-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	candidate := filepath.Join(staging, "policies.json")
	if err := os.WriteFile(candidate, append(contents, '\n'), 0644); err != nil {
		return err
	}
	fmt.Fprintln(output, "Links abrem por", handler+". Desativar o aviso de navegador padrão do Firefox em", path+".")
	if err := commands.interactive("sudo", "install", "-D", "-m", "0644", "--", candidate, path); err != nil {
		return fmt.Errorf("gravar as políticas do Firefox: %w", err)
	}
	return nil
}
