package main

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type screen int

const (
	screenMain screen = iota
	screenSystem
	screenVPSSetup
	screenStorage
	screenPrograms
	screenEssentials
	screenTerminalTools
	screenDrivers
	screenDocker
	screenFish
	screenFastfetch
	screenTerminal
	screenPreinstalled
	screenServer
	screenDNS
	screenSwap
	screenProgramming
	screenAIAgents
	screenPiAgent
	screenGit
	screenMise
	screenSecurity
	screenSSH
	screenSSHKeys
	screenFirewall
	screenCasaOS
	screenWebBrowser
	screenMiseLogins
	screenLoginAWS
	screenLoginGCloud
	screenLoginAzure
	screenLoginRailway
	screenLoginGitHub
	screenLoginGitLab
	screenLoginHeroku
	screenLoginRender
	screenLoginSentry
	screenLoginMaple
	screenLoginAxiom
	screenLoginLinear
	screenLoginFirebase
	screenLoginCloudflare
	screenLoginWrangler
	screenLoginVercel
	screenLoginNeon
	screenLoginExpo
	screenLoginClaude
	screenLoginCodex
	screenLoginCopilot
	screenLoginGemini
	screenLoginAntigravity
	screenLoginNPM
	screenNoctalia
	screenProtonPass
	screenJob
)

var screenTitles = map[screen]string{
	screenMain:          "Menu principal",
	screenSystem:        "Sistema Operacional",
	screenVPSSetup:      "Preparar VPS",
	screenStorage:       "Armazenamento e projetos",
	screenPrograms:      "Programas",
	screenEssentials:    "Ferramentas Essenciais",
	screenTerminalTools: "Ferramentas de Terminal",
	screenDrivers:       "Drivers",
	screenDocker:        "Docker",
	screenFish:          "Fish",
	screenFastfetch:     "Fastfetch",
	screenTerminal:      "Terminal",
	screenPreinstalled:  "Aplicativos pré-instalados",
	screenServer:        "Servidor",
	screenDNS:           "DNS",
	screenSwap:          "Swap",
	screenProgramming:   "Programação",
	screenAIAgents:      "Agentes de IA",
	screenPiAgent:       "Pi Agent",
	screenGit:           "Git",
	screenMise:          "Mise",
	screenSecurity:      "Segurança",
	screenSSH:           "SSH",
	screenSSHKeys:       "Chaves autorizadas",
	screenFirewall:      "Firewall",
	screenCasaOS:        "CasaOS",
	screenWebBrowser:    "Navegador Web",
	screenMiseLogins:    "Login das CLIs",
	screenNoctalia:      "Noctalia",
	screenProtonPass:    "Proton Pass",
}

type tickMsg time.Time
type statusResult struct {
	request int
	status  networkStatus
}

type model struct {
	profile       profile
	osID          string
	start, now    time.Time
	width, height int
	screen        screen
	stack         []screen
	cursor        [screenJob]int
	job           *jobRun
	jobScroll     int
	prompt        *jobPrompt
	status        networkStatus
	docker        dockerStatus
	statusRequest int
	dependency    dependencyResult
}

func newMenu(hostname string) model {
	return newMenuForOS(hostname, systemOSID())
}

func newMenuForOS(hostname, osID string) model {
	now := time.Now()
	device := identifyProfile(hostname)
	if device.prefix == "homeprod" && osID == "ubuntu" {
		device.environment = "Ubuntu"
	}
	return model{profile: device, osID: osID, start: now, now: now, width: 80, height: 24}
}

func tick() tea.Cmd {
	return tea.Tick(time.Second/30, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Init() tea.Cmd {
	if m.profile.sshKeyName() == "" && !m.profile.isServer() {
		return tick()
	}
	return tea.Batch(tick(), m.loadStatus())
}

type menuItem struct {
	title, desc string
	action      string
	goTo        screen
	quit        bool
	disabled    bool
}

func (m model) items() []menuItem {
	items := screenItems(m.screen, m.profile)
	for i := range items {
		items[i].disabled = !m.menuItemAvailable(items[i])
		if reason := m.dependencyBlock(items[i]); reason != "" {
			items[i].disabled = true
			items[i].desc = reason
		}
	}
	return items
}

func (m model) menuItemAvailable(item menuItem) bool {
	if m.profile.isHomeProdArch(m.osID) && homeProdMenuItem(m.screen, item) {
		return true
	}
	workstation := m.profile.sshKeyName() != ""
	homelab := m.profile.prefix == "homelab" && m.osID == "ubuntu"
	server := homelab || m.profile.isHomeProdArch(m.osID) || m.profile.prefix == "homeprod" && m.osID == "ubuntu"
	switch {
	case item.quit:
		return true
	case item.goTo == screenVPSSetup || item.action == "homeprod-packages" || item.action == "homeprod-user" || item.action == "enable-docker" || item.action == "setup-kuma" || item.action == "setup-portainer":
		return m.profile.isHomeProdArch(m.osID)
	case item.goTo == screenCasaOS || item.action == "homelab-casaos":
		return homelab
	case item.goTo == screenSystem:
		return workstation || server
	case item.goTo == screenPrograms:
		return workstation || homelab
	case item.action == "setup-turing" || item.action == "setup-ollama":
		return m.profile.prefix == "desktop"
	case item.goTo == screenStorage || item.action == "sdk-links" || item.action == "storage-links" || item.action == "setup-workspaces":
		return m.profile.canMigrateSDK(m.osID)
	case item.goTo == screenPreinstalled || item.action == "remove-preinstalled":
		return m.profile.canRemovePreinstalledApps(m.osID)
	case item.goTo == screenFish || item.goTo == screenFastfetch || item.goTo == screenTerminalTools ||
		item.action == "setup-fish" || item.action == "setup-fastfetch" || item.action == "terminal-tools":
		return workstation || homelab
	case item.goTo == screenServer || item.goTo == screenSwap || item.action == "setup-swap":
		return server
	case item.goTo == screenDNS || item.action == "homelab-dns":
		return homelab
	case item.goTo == screenSecurity || item.goTo == screenSSH || item.action == "configure":
		return workstation || server
	case item.goTo == screenFirewall || item.action == "firewall":
		return server || workstation && m.status.sshReady
	default:
		return workstation
	}
}

func screenItems(page screen, device profile) []menuItem {
	const firewallDesc = "Ativar o UFW e aplicar a política de rede"
	switch page {
	case screenVPSSetup:
		return []menuItem{
			{title: "Instalar pacotes básicos", desc: "Atualizar o Arch Linux e instalar ferramentas básicas", action: "homeprod-packages"},
			{title: "Configurar usuário alsgy", desc: "Criar ou reaproveitar a conta, definir senha e habilitar sudo", action: "homeprod-user"},
		}
	case screenSystem:
		return []menuItem{
			{title: "Mouse personalizado", desc: "Configurar o cursor FrierenBLZ no Niri", action: "cursor"},
			{title: "Migrar pastas para /mnt/sdk", desc: "Mover dados e criar os links previstos para este perfil", action: "sdk-links"},
			{title: "Fish", desc: "Configurar o shell Fish", goTo: screenFish},
			{title: "Fastfetch", desc: "Configurar as informações exibidas no terminal", goTo: screenFastfetch},
			{title: screenTitles[screenServer], desc: "Preparação e serviços do servidor", goTo: screenServer},
			{title: "Papéis de parede", desc: "Copiar as imagens para ~/.wallpapers", action: "wallpapers"},
			{title: "Noctalia", desc: "Conferir plugins e aplicar a configuração", goTo: screenNoctalia},
			{title: screenTitles[screenStorage], desc: "Migrar pastas pessoais e preparar ~/Projects", goTo: screenStorage},
			{title: "Niri", desc: "Aplicar regras, atalhos e autostart do Dotfiles", action: "setup-niri"},
		}
	case screenNoctalia:
		return []menuItem{
			{title: "Requisitos dos plugins", desc: "Verificar os plugins instalados e os que faltam", action: "noctalia-requirements"},
			{title: "Aplicar configuração", desc: "Aplicar settings.toml e state.toml", action: "setup-noctalia"},
		}
	case screenStorage:
		return []menuItem{
			{title: "Migrar pastas para /mnt/storage", desc: "Arquivar as pastas locais com conteúdo e criar os links", action: "storage-links"},
			{title: "Configurar ~/Projects", desc: "Criar o link para /mnt/workspaces", action: "setup-workspaces"},
		}
	case screenPrograms:
		return []menuItem{
			{title: "Ferramentas Essenciais", desc: "Instalar ferramentas básicas do sistema", goTo: screenEssentials},
			{title: "Ferramentas de Terminal", desc: "Instalar utilitários de linha de comando", goTo: screenTerminalTools},
			{title: "Drivers", desc: "Instalar headers do kernel e utilitários gráficos", goTo: screenDrivers},
			{title: "Terminal", desc: "Instalar o Kitty", goTo: screenTerminal},
			{title: "Instalar ArtCraft Launcher", desc: "Instalar artcraft-launcher-bin pelo yay", action: "install-artcraft-launcher"},
			{title: "Instalar Zed", desc: "Instalar o editor pelo Pacman", action: "install-zed"},
			{title: "Configurar Obsidian", desc: "Instalar o aplicativo e aplicar a aparência", action: "setup-obsidian"},
			{title: "Configurar Turing Smart Screen", desc: "Preparar Python 3.13, suporte a GPU AMD e tema Frieren", action: "setup-turing"},
			{title: screenTitles[screenPreinstalled], desc: "Remover Alacritty, Meld e Shelly", goTo: screenPreinstalled},
			{title: "Configurar Discord e BetterDiscord", desc: "Instalar o Discord Stable e importar temas e plugins", action: "setup-discord"},
			{title: "Instalar Android Studio", desc: "Instalar o binário oficial pelo yay", action: "install-android-studio"},
		}
	case screenEssentials:
		return []menuItem{{title: "Instalar ferramentas essenciais", action: "essential-tools"}}
	case screenTerminalTools:
		return []menuItem{
			{title: "Instalar yay", desc: "Compilar o pacote do AUR em ~/.aur/yay", action: "install-yay"},
			{title: "Instalar ferramentas de terminal", desc: "Instalar utilitários como bat, jq e ripgrep", action: "terminal-tools"},
			{title: "Instalar Posting", desc: "Instalar o cliente HTTP com uv e Python 3.13", action: "install-posting"},
			{title: "Instalar LunarVim", desc: "Instalar o editor com Neovim 0.9.5 pelo Mise", action: "install-lunarvim"},
		}
	case screenDrivers:
		return []menuItem{{title: "Instalar headers e utilitários gráficos", action: "drivers"}}
	case screenDocker:
		return []menuItem{
			{title: "Configurar Docker", desc: "Instalar Docker e aplicar a configuração do ambiente", action: "setup-docker"},
			{title: "Ambiente Sandbox", desc: "Criar um Distrobox Arch Linux com Docker", action: "setup-distrobox"},
			{title: "Iniciar e habilitar Docker", desc: "Ativar o serviço no boot e restaurar acesso ao grupo docker", action: "enable-docker"},
			{title: "Subir Uptime Kuma e Cloudflare Tunnel", desc: "Iniciar a stack privada com o túnel já configurado", action: "setup-kuma"},
			{title: "Subir Portainer e Cloudflare Tunnel", desc: "Iniciar o painel privado de administração do Docker", action: "setup-portainer"},
		}
	case screenFish:
		return []menuItem{{title: "Configurar Fish", desc: "Instalar as dependências e aplicar o config.fish", action: "setup-fish"}}
	case screenFastfetch:
		return []menuItem{{title: "Configurar Fastfetch", desc: "Instalar Fastfetch e Chafa e preparar a foto de perfil", action: "setup-fastfetch"}}
	case screenTerminal:
		return []menuItem{{title: "Instalar Kitty", desc: "Instalar o terminal pelo Pacman", action: "install-kitty"}}
	case screenPreinstalled:
		return []menuItem{{title: "Remover aplicativos", desc: "Desinstalar Alacritty, Meld e Shelly e apagar seus dados", action: "remove-preinstalled"}}
	case screenServer:
		return []menuItem{
			{title: screenTitles[screenVPSSetup], desc: "Instalar pacotes básicos e preparar o usuário administrador", goTo: screenVPSSetup},
			{title: screenTitles[screenDNS], desc: "Configurar a resolução DNS do servidor", goTo: screenDNS},
			{title: screenTitles[screenSwap], desc: "Preparar memória de troca persistente", goTo: screenSwap},
			{title: screenTitles[screenCasaOS], desc: "Instalar o CasaOS no Ubuntu", goTo: screenCasaOS},
		}
	case screenDNS:
		return []menuItem{{title: "Liberar porta 53 (DNS)", desc: "Desativar o stub do systemd-resolved e preservar a resolução DNS", action: "homelab-dns"}}
	case screenSwap:
		return []menuItem{{title: "Configurar swap", desc: "Criar e ativar um arquivo de swap persistente", action: "setup-swap"}}
	case screenProgramming:
		return []menuItem{
			{title: "Git", desc: "Instalar Git e configurar a assinatura de commits", goTo: screenGit},
			{title: "Mise", desc: "Configurar o Mise e instalar as ferramentas", goTo: screenMise},
			{title: "Docker", desc: "Instalar Docker e ferramentas de contêineres", goTo: screenDocker},
			{title: screenTitles[screenMiseLogins], desc: "Autenticar nas ferramentas instaladas pelo Mise", goTo: screenMiseLogins},
			{title: "Instalar Rust", desc: "Configurar a toolchain estável com Rustup", action: "install-rust"},
			{title: "Instalar Android CLI", desc: "Instalar o comando android do Google", action: "install-android-cli"},
		}
	case screenAIAgents:
		return []menuItem{
			{title: "Pi Agent", desc: "Configurar o Pi e seus pacotes", goTo: screenPiAgent},
			{title: "Configurar Ollama (AMD)", desc: "Ativar ROCm e armazenar os modelos em /mnt/storage", action: "setup-ollama"},
		}
	case screenPiAgent:
		return []menuItem{{title: "Configurar Pi Agent", desc: "Aplicar settings.json e instalar as extensões", action: "setup-pi-agent"}}
	case screenMiseLogins:
		items := make([]menuItem, 0, len(miseLogins))
		for _, login := range miseLogins {
			items = append(items, menuItem{title: login.title, desc: login.forProfile(device).commandLine(), goTo: login.page})
		}
		return items
	case screenGit:
		return []menuItem{{title: "Configurar Git", desc: "Instalar ferramentas e aplicar a configuração global", action: "setup-git"}}
	case screenMise:
		return []menuItem{{title: "Configurar Mise e instalar ferramentas", desc: "Aplicar o mise.toml e executar mise install", action: "setup-mise"}}
	case screenSecurity:
		return []menuItem{
			{title: "SSH", desc: "Configurar SSH e gerenciar chaves autorizadas", goTo: screenSSH},
			{title: "Firewall", desc: firewallDesc, goTo: screenFirewall},
			{title: "Proton Pass", desc: "Instalar a CLI e iniciar o login", goTo: screenProtonPass},
		}
	case screenProtonPass:
		return []menuItem{{title: "Instalar e fazer login", desc: "Instalar a CLI e executar pass-cli login", action: "proton-pass"}}
	case screenSSH:
		return []menuItem{
			{title: "Configurar SSH", desc: "Configurar o acesso por chave pública", action: "configure"},
			{title: "Criar chave SSH", desc: "Gerar um par de chaves Ed25519", action: "generate"},
			{title: "Chaves autorizadas", desc: "Adicionar, visualizar e remover chaves públicas", goTo: screenSSHKeys},
		}
	case screenSSHKeys:
		return []menuItem{
			{title: "Adicionar chave pública", desc: "Colar chave pública de um dispositivo", action: "add"},
			{title: "Visualizar chaves atuais", desc: "Mostrar chaves autorizadas e fingerprints", action: "list"},
			{title: "Remover chave pública", desc: "Escolher e confirmar a remoção de uma chave", action: "remove"},
		}
	case screenFirewall:
		return []menuItem{{title: "Configurar Firewall", desc: firewallDesc, action: "firewall"}}
	case screenCasaOS:
		return []menuItem{{title: "Instalar CasaOS", desc: "Executar o instalador oficial e preparar o acesso ao Docker", action: "homelab-casaos"}}
	case screenWebBrowser:
		return []menuItem{{title: "Instalar Firefox", desc: "Instalar e definir como navegador padrão", action: "install-firefox"}}
	case screenJob:
		return nil
	}
	if login, ok := miseLoginForScreen(page); ok {
		return []menuItem{{title: "Fazer login", desc: login.forProfile(device).commandLine(), action: "mise-login-" + login.argv[0]}}
	}
	return []menuItem{
		{title: "Sistema Operacional", desc: "Configurar o sistema e a aparência", goTo: screenSystem},
		{title: "Segurança", desc: "Configurar SSH, firewall e Proton Pass", goTo: screenSecurity},
		{title: "Navegador Web", desc: "Instalar e definir o Firefox como navegador padrão", goTo: screenWebBrowser},
		{title: "Programação", desc: "Configurar ferramentas de desenvolvimento", goTo: screenProgramming},
		{title: "Agentes de IA", desc: "Configurar agentes e ferramentas de IA", goTo: screenAIAgents},
		{title: screenTitles[screenPrograms], desc: "Instalar programas e remover aplicativos pré-instalados", goTo: screenPrograms},
		{title: "Sair", desc: "Até a próxima!", quit: true},
	}
}

func (m model) loadStatus() tea.Cmd {
	return func() tea.Msg {
		return statusResult{m.statusRequest, readNetworkStatus(m.profile, m.osID)}
	}
}

func (m model) refresh() (model, tea.Cmd) {
	if check := dependencyCheck(m.screen); check != nil {
		m.statusRequest++
		m.dependency = dependencyResult{}
		request := m.statusRequest
		return m, func() tea.Msg { return dependencyResult{request, check()} }
	}
	if m.screen == screenDocker {
		headless := m.profile.isHomeProdArch(m.osID)
		m.docker = dockerStatus{}
		m.statusRequest++
		request := m.statusRequest
		return m, func() tea.Msg { return dockerStatusResult{request, readDockerStatus(headless)} }
	}
	if m.profile.sshKeyName() != "" || m.profile.isServer() {
		m.statusRequest++
		return m, m.loadStatus()
	}
	return m, nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		m.now = time.Time(msg)
		return m, tick()
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case statusResult:
		if msg.request == m.statusRequest {
			m.status = msg.status
		}
	case dockerStatusResult:
		if msg.request == m.statusRequest {
			m.docker = msg.status
		}
	case dependencyResult:
		if msg.request == m.statusRequest {
			m.dependency = msg
		}
	case actionResult:
		if m.job != nil {
			m.job.done, m.job.result = true, msg
		}
	case jobPrompt:
		m.prompt = &msg
		return m, nil
	case jobTerminalRequest:
		return m, openJobTerminal(msg)
	case jobTerminalResult:
		msg.request.reply <- msg.err
		return m, m.job.nextEvent()
	case tea.KeyMsg:
		if m.prompt != nil {
			return m.handlePromptKey(msg)
		}
		if m.screen == screenJob {
			return m.handleJobKey(msg.String())
		}
		return m.handleKey(msg.String())
	}
	return m, nil
}

func (m model) handleJobKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "ctrl+c":
		if m.job.done {
			return m, tea.Quit
		}
	case "up", "k", "down", "j":
		width, rows := m.jobSize()
		limit := max(len(m.job.lines(width))-rows, 0)
		step := 1
		if key == "up" || key == "k" {
			step = -1
		}
		m.jobScroll = min(max(min(m.jobScroll, limit)+step, 0), limit)
	case "enter", "esc", "left", "h", "backspace", " ", "q":
		if m.job.done {
			m.job = nil
			return m.back()
		}
	}
	return m, nil
}

func (m model) back() (model, tea.Cmd) {
	if len(m.stack) == 0 {
		return m, nil
	}
	m.screen = m.stack[len(m.stack)-1]
	m.stack = m.stack[:len(m.stack)-1]
	return m.refresh()
}

func (m model) handleKey(key string) (tea.Model, tea.Cmd) {
	items := m.items()
	cur := m.menuCursor(items)
	switch key {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "up", "k":
		m.cursor[m.screen] = nextMenuItem(items, cur, -1)
	case "down", "j", "tab":
		m.cursor[m.screen] = nextMenuItem(items, cur, 1)
	case "esc", "left", "h", "backspace":
		return m.back()
	case "enter", "right", "l", " ":
		if len(items) > 0 {
			return m.selectItem(items[cur])
		}
	default:
		if len(key) == 1 {
			if index := int(key[0]) - '1'; index >= 0 && index < len(items) && !items[index].disabled {
				m.cursor[m.screen] = index
				return m.selectItem(items[index])
			}
		}
	}
	return m, nil
}

func (m model) menuCursor(items []menuItem) int {
	index := m.cursor[m.screen]
	if len(items) > 0 && items[index].disabled {
		return nextMenuItem(items, index, 1)
	}
	return index
}

func nextMenuItem(items []menuItem, index, direction int) int {
	for step := 1; step <= len(items); step++ {
		next := (index + step*direction + len(items)) % len(items)
		if !items[next].disabled {
			return next
		}
	}
	return index
}

func (m model) selectItem(item menuItem) (tea.Model, tea.Cmd) {
	switch {
	case item.disabled || !m.menuItemAvailable(item) || m.dependencyBlock(item) != "":
		return m, nil
	case item.quit:
		return m, tea.Quit
	case item.action != "":
		m.stack = append(m.stack, m.screen)
		m.screen = screenJob
		m.jobScroll = 0
		action := m.profile.menuAction(item.action)
		var cmd tea.Cmd
		m.job, cmd = startLocalJob(m.profile, item.title, consoleActionForArgs(actionArgs(action)))
		return m, cmd
	default:
		m.stack = append(m.stack, m.screen)
		m.screen = item.goTo
		return m.refresh()
	}
}
