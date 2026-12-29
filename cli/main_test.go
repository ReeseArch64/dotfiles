package main

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func actionCommand(action, _ string) (*exec.Cmd, error) {
	args := actionArgs(action)
	if consoleActionForArgs(args) == nil {
		return nil, fmt.Errorf("ação sem handler: %s", action)
	}
	return exec.Command("dotfiles", args...), nil
}

func findMenuLink(m model, target screen) (menuItem, bool) {
	for _, item := range m.items() {
		if item.goTo == target {
			return item, true
		}
	}
	return menuItem{}, false
}

func openMenu(t *testing.T, m model, target screen) model {
	t.Helper()
	item, found := findMenuLink(m, target)
	if !found {
		t.Fatalf("%s ausente em %s: %v", screenTitle(target), screenTitle(m.screen), menuTitles(m.items()))
	}
	next, _ := m.selectItem(item)
	child := next.(model)
	if child.screen != target {
		t.Fatalf("não abriu %s: %v", screenTitle(target), item)
	}
	return child
}

func TestMenuSelectsSSHKeyByHostname(t *testing.T) {
	for _, tt := range []struct {
		host, osID, key, subtitle string
	}{
		{"desktop-alan", "cachyos", "id_desktop", "CachyOS · Niri · Noctalia Shell · by ReeseArch64 · Desktop"},
		{"LAPTOP-ALAN", "omarchy", "id_laptop", "Omarchy · Hyprland · by ReeseArch64 · Laptop"},
		{"homeprod-alan", "arch", "", "Arch Linux · by ReeseArch64 · HomeProd"},
		{"HOMELAB-ALAN", "ubuntu", "", "Ubuntu · by ReeseArch64 · Homelab"},
		{"homeploy-alan", "ubuntu", "", "Ubuntu · by ReeseArch64 · HomePloy"},
		{"desktop-laptop", "arch", "", "Sem suporte · by ReeseArch64"},
		{"homelab-homeprod", "ubuntu", "", "Sem suporte · by ReeseArch64"},
		{"notebook", "arch", "", "Sem suporte · by ReeseArch64"},
	} {
		t.Run(tt.host, func(t *testing.T) {
			m := newMenuForOS(tt.host, tt.osID)
			m.width = 100
			if got := m.profile.sshKeyName(); got != tt.key || !strings.Contains(m.View(), tt.subtitle+" · v"+version) {
				t.Fatalf("identidade: %q, %q", got, m.subtitle())
			}
		})
	}
}

func TestWorkstationCatalogRoutes(t *testing.T) {
	for _, hostname := range []string{"desktop"} {
		m := newMenuForOS(hostname, "cachyos")
		programming := openMenu(t, m, screenProgramming)
		programs := openMenu(t, m, screenPrograms)
		system := openMenu(t, m, screenSystem)
		if height := lipgloss.Height(system.View()); height != system.height {
			t.Fatalf("menu do sistema ocupa %d linhas em terminal com %d", height, system.height)
		}
		noctalia := openMenu(t, system, screenNoctalia)
		if !noctalia.items()[1].disabled {
			t.Fatal("Noctalia deve verificar requisitos antes de aplicar")
		}
		noctalia.dependency = dependencyResult{request: noctalia.statusRequest}
		for _, tt := range []struct {
			menu   model
			action string
			flags  []string
		}{
			{programming, "install-rust", []string{"--packages", "install-rust"}},
			{programming, "install-android-cli", []string{"--packages", "install-android-cli"}},
			{openMenu(t, programming, screenGit), "setup-git", []string{"--setup-git"}},
			{openMenu(t, programming, screenMise), "setup-mise", []string{"--setup-mise"}},
			{openMenu(t, m, screenWebBrowser), "install-firefox", []string{"--packages", "install-firefox"}},
			{system, "wallpapers", []string{"--wallpapers"}},
			{system, "setup-niri", []string{"--setup-niri"}},
			{openMenu(t, system, screenStorage), "sdk-links", []string{"--sdk-links"}},
			{openMenu(t, system, screenStorage), "storage-links", []string{"--storage-links"}},
			{openMenu(t, system, screenStorage), "setup-workspaces", []string{"--setup-workspaces"}},
			{openMenu(t, system, screenFish), "setup-fish", []string{"--terminal-config", "fish"}},
			{openMenu(t, system, screenFastfetch), "setup-fastfetch", []string{"--terminal-config", "fastfetch"}},
			{noctalia, "setup-noctalia", []string{"--setup-noctalia"}},
			{programs, "install-artcraft-launcher", []string{"--packages", "install-artcraft-launcher"}},
			{programs, "install-termius", []string{"--packages", "install-termius"}},
			{programs, "install-zed", []string{"--packages", "install-zed"}},
			{programs, "setup-obsidian", []string{"--packages", "setup-obsidian"}},
			{programs, "setup-discord", []string{"--packages", "setup-discord"}},
			{programs, "install-android-studio", []string{"--packages", "install-android-studio"}},
			{openMenu(t, programs, screenTerminal), "install-kitty", []string{"--packages", "install-kitty"}},
			{openMenu(t, programs, screenDrivers), "drivers", []string{"--packages", "drivers"}},
			{openMenu(t, programs, screenEssentials), "essential-tools", []string{"--packages", "essential-tools"}},
			{openMenu(t, programs, screenTerminalTools), "terminal-tools", []string{"--packages", "terminal-tools"}},
		} {
			items := tt.menu.items()
			i := slices.IndexFunc(items, func(item menuItem) bool { return item.action == tt.action })
			if i < 0 || items[i].disabled {
				t.Fatalf("ação %s indisponível: %v", tt.action, items)
			}
			if got := actionArgs(items[i].action); !slices.Equal(got, tt.flags) || consoleActionForArgs(got) == nil {
				t.Fatalf("ação %s tem rota incorreta: %v", tt.action, got)
			}
		}
		items := programs.items()
		if got := slices.ContainsFunc(items, func(item menuItem) bool { return item.action == "setup-turing" }); got != (hostname == "desktop") {
			t.Fatalf("Turing não respeita perfil: %v", items)
		}
	}
}

func TestMenuStructureAndAvailability(t *testing.T) {
	for _, tt := range []struct {
		hostname, osID string
		main           []string
		security       []string
		ssh            []string
	}{
		{"desktop", "cachyos", []string{"Sistema Operacional", "Segurança", "Navegador Web", "Programação", "Agentes de IA", "Programas", "Sair"}, []string{"SSH", "Firewall", "Proton Pass"}, []string{"Configurar SSH", "Criar chave SSH", "Chaves autorizadas"}},
		{"laptop", "omarchy", []string{"Segurança", "Navegador Web", "Programação", "Agentes de IA", "Sair"}, []string{"SSH", "Firewall", "Proton Pass"}, []string{"Configurar SSH", "Criar chave SSH", "Chaves autorizadas"}},
		{"laptop", "cachyos", []string{"Sair"}, nil, nil},
		{"desktop", "omarchy", []string{"Sair"}, nil, nil},
		{"homelab", "ubuntu", []string{"Sistema Operacional", "Segurança", "Programas", "Sair"}, []string{"SSH", "Firewall"}, []string{"Configurar SSH"}},
		{"homeprod", "arch", []string{"Sistema Operacional", "Segurança", "Programação", "Agentes de IA", "Programas", "Sair"}, []string{"SSH", "Firewall"}, []string{"Configurar SSH", "Chave SSH de saída"}},
		{"homeprod", "ubuntu", []string{"Sistema Operacional", "Segurança", "Sair"}, []string{"SSH", "Firewall"}, []string{"Configurar SSH"}},
		{"homeploy", "ubuntu", []string{"Sistema Operacional", "Segurança", "Infraestrutura de deploy", "Serviços do HomePloy", "Sair"}, []string{"SSH", "Firewall"}, []string{"Configurar SSH"}},
		{"homeploy", "arch", []string{"Sair"}, nil, nil},
		{"desktop", "ubuntu", []string{"Sair"}, nil, nil},
		{"homeprod", "cachyos", []string{"Sair"}, nil, nil},
		{"homelab", "arch", []string{"Sair"}, nil, nil},
		{"unknown", "arch", []string{"Sair"}, nil, nil},
	} {
		t.Run(tt.hostname+"/"+tt.osID, func(t *testing.T) {
			menu := newMenuForOS(tt.hostname, tt.osID)
			menu.status.sshReady = true
			menu.statusRequest = 1
			menu.dependency = dependencyResult{request: 1}
			menu.docker = dockerStatus{loaded: true, firefox: true, active: true}
			for page := screenMain; page < screenJob; page++ {
				menu.screen = page
				items := menu.items()
				var enabled []string
				for _, item := range items {
					if !menu.menuItemAvailable(item) {
						t.Fatalf("item incompatível visível em %s: %v", screenTitle(page), item)
					}
					if item.action != "" {
						args := actionArgs(menu.profile.menuAction(item.action))
						if consoleActionForArgs(args) == nil {
							t.Fatalf("ação sem rota: %s, %v", item.action, args)
						}
					}
					if !item.disabled {
						enabled = append(enabled, item.title)
					}
				}
				switch page {
				case screenMain:
					if !slices.Equal(enabled, tt.main) {
						t.Fatalf("menu principal habilitado: %v", enabled)
					}
				case screenSecurity:
					if !slices.Equal(enabled, tt.security) {
						t.Fatalf("menu Segurança habilitado: %v", enabled)
					}
				case screenSSH:
					if !slices.Equal(enabled, tt.ssh) {
						t.Fatalf("menu SSH habilitado: %v", enabled)
					}
				}
			}
		})
	}
}

func TestMenuNavigationSkipsUnavailableItems(t *testing.T) {
	menu := newMenuForOS("homelab", "ubuntu")
	if _, found := findMenuLink(menu, screenWebBrowser); found {
		t.Fatal("Navegador Web visível no Homelab")
	}
	if next, _ := menu.handleKey("3"); next.(model).screen != screenPrograms {
		t.Fatal("atalhos não foram compactados após ocultar itens")
	}
	next, _ := menu.handleKey("down")
	next, _ = next.(model).handleKey("down")
	if got := next.(model).menuCursor(next.(model).items()); got != 2 {
		t.Fatalf("seleção seguinte deveria ser Programas: %d", got)
	}
	next, _ = next.(model).handleKey("enter")
	if next.(model).screen != screenPrograms {
		t.Fatal("Enter não abriu Programas")
	}
}

func TestSDKMigrationOnlyOnCachyOSWorkstations(t *testing.T) {
	for _, tt := range []struct {
		host, release string
		allowed       bool
	}{
		{"desktop", "ID=cachyos\n", true},
		{"laptop", "ID=\"cachyos\"\n", false},
		{"laptop", "ID=omarchy\nID_LIKE=arch\n", false},
		{"desktop", "ID=ubuntu\n", false},
		{"homelab", "ID=cachyos\n", false},
		{"homeprod", "ID=ubuntu\n", false},
		{"desktop", "", false},
	} {
		m := newMenu(tt.host)
		m.osID = osReleaseID(tt.release)
		m.screen = screenStorage
		visible := slices.ContainsFunc(m.items(), func(item menuItem) bool { return item.action == "sdk-links" })
		if visible != tt.allowed || m.profile.canMigrateSDK(m.osID) != tt.allowed {
			t.Fatalf("host %s, os-release %q: migração SDK deveria estar habilitada=%t", tt.host, tt.release, tt.allowed)
		}
	}
}

func TestLegacyMenuCardsAndCursor(t *testing.T) {
	m := newMenuForOS("laptop-alan", "omarchy")
	m.width, m.height = 100, 35
	m.status = networkStatus{loaded: true, sshInstalled: true, sshActive: true, sshEnabled: true, port: "22", password: "no", root: "no"}
	security, _ := m.handleKey("1")
	m = security.(model)
	view := ansi.Strip(m.View())
	for _, want := range []string{"Menu principal › Segurança", "▌ SSH", "▌ Configurar SSH e gerenciar chaves autorizadas", "Firewall 2", "Requer SSH configurado", "1-9 atalho"} {
		if !strings.Contains(view, want) {
			t.Fatalf("menu principal deve conter %q", want)
		}
	}
	blocked, cmd := m.handleKey("2")
	if blocked.(model).screen != screenSecurity || cmd != nil {
		t.Fatal("o firewall deve ficar desabilitado antes de configurar SSH")
	}
	m.status.sshReady = true
	firewall, _ := m.handleKey("2")
	if view := ansi.Strip(firewall.(model).View()); !strings.Contains(view, "Segurança › Firewall") || !strings.Contains(view, "LAN") {
		t.Fatalf("cartão de firewall ausente: %s", view)
	}
	ssh, _ := m.handleKey("1")
	if view := ansi.Strip(ssh.(model).View()); !strings.Contains(view, "Segurança › SSH") || !strings.Contains(view, "rodando (sshd.service)") {
		t.Fatalf("cartão de SSH ausente: %s", view)
	}
	keys, _ := ssh.(model).handleKey("3")
	if view := ansi.Strip(keys.(model).View()); !strings.Contains(view, "Segurança › SSH ›") ||
		!strings.Contains(view, "Chaves autorizadas") {
		t.Fatalf("caminho do submenu de chaves ausente: %s", view)
	}
	job, cmd := keys.(model).handleKey("1")
	if cmd == nil || job.(model).screen != screenJob {
		t.Fatal("selecionar ação deve abrir uma tela de execução")
	}
	done, _ := job.Update(actionResult{})
	if !strings.Contains(ansi.Strip(done.View()), "Concluído") {
		t.Fatal("tela de execução não mostra resultado")
	}
	back, _ := done.(model).handleJobKey("q")
	back, _ = back.(model).handleKey("esc")
	if back.(model).screen != screenSSH || back.(model).cursor[screenSSH] != 2 {
		t.Fatal("retorno deve preservar a posição no menu SSH")
	}
}

func menuTitles(items []menuItem) []string {
	var titles []string
	for _, item := range items {
		titles = append(titles, item.title)
	}
	return titles
}
