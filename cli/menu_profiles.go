package main

import "strings"

// Capabilities belong to actions. A section is visible only if one of its
// descendants is supported, independent of dependencies installed at runtime.
func (p profile) supportsMenuAction(osID, action string) bool {
	workstation := p.supportsWorkstation(osID)
	homelab := p.prefix == "homelab" && osID == "ubuntu"
	homeprod := p.isHomeProdArch(osID)
	homeploy := p.isHomePloy(osID)
	if strings.HasPrefix(action, "homeploy-") {
		return homeploy
	}
	if strings.HasPrefix(action, "mise-login-") {
		return workstation || homeprod
	}
	switch action {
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
		return homelab || p.prefix == "homeprod" && p.supportsServer(osID)
	case "configure", "firewall":
		return workstation || p.supportsServer(osID)
	case "generate", "setup-git", "setup-mise", "setup-docker":
		return workstation || homeprod
	default:
		return workstation
	}
}
