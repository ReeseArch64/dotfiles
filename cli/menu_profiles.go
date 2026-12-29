package main

import "strings"

// Omarchy already provides the Laptop's desktop, terminal and tools, so it
// only receives development, security, AI agent and browser actions.
var laptopActions = map[string]bool{
	"setup-git": true, "setup-mise": true, "setup-docker": true, "setup-pi-agent": true,
	"configure": true, "generate": true, "add": true, "list": true, "remove": true,
	"firewall": true, "proton-pass": true, "install-firefox": true,
}

func (p profile) supportsLaptopAction(action string) bool {
	if command, ok := strings.CutPrefix(action, "mise-login-"); ok {
		return p.supportsMiseLogin(command)
	}
	return laptopActions[action]
}

// Capabilities belong to actions. A section is visible only if one of its
// descendants is supported, independent of dependencies installed at runtime.
func (p profile) supportsMenuAction(osID, action string) bool {
	workstation := p.supportsWorkstation(osID)
	homelab := p.prefix == "homelab" && osID == "ubuntu"
	homeprod := p.prefix == "homeprod" && p.isArchVPS(osID)
	homeploy := p.isHomePloy(osID)
	if p.prefix == "laptop" {
		return workstation && p.supportsLaptopAction(action)
	}
	if p.prefix == "homeoffice" {
		return p.isArchVPS(osID) && p.supportsHomeOfficeAction(action)
	}
	if strings.HasPrefix(action, "homeploy-") {
		return homeploy
	}
	if strings.HasPrefix(action, "mise-login-") {
		return workstation || homeprod
	}
	switch action {
	case "setup-gpg":
		return false
	case "homeprod-packages", "homeprod-user", "enable-docker", "setup-kuma", "setup-portainer", "setup-paperclip", "setup-obsidian-sync":
		return homeprod
	case "homelab-casaos", "homelab-dns":
		return homelab
	case "setup-turing", "setup-ollama":
		return workstation && p.prefix == "desktop"
	case "sdk-links", "storage-links", "setup-workspaces":
		return p.canMigrateSDK(osID)
	case "remove-preinstalled":
		return p.canRemovePreinstalledApps(osID)
	case "setup-fish", "setup-fastfetch":
		return workstation || homelab || homeprod || homeploy
	case "terminal-tools":
		return workstation || homelab || homeprod
	case "setup-swap":
		return homelab || homeploy || p.prefix == "homeprod" && p.supportsServer(osID)
	case "configure", "firewall":
		return workstation || p.supportsServer(osID)
	case "generate", "setup-git", "setup-mise", "setup-docker", "setup-pi-agent":
		return workstation || homeprod
	default:
		return workstation
	}
}
