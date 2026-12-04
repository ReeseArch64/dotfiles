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
	screenPloyInfra
	screenPloyServices
	screenPloyData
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
	screenPloyInfra:     "Infraestrutura de deploy",
	screenPloyServices:  "Serviços do HomePloy",
	screenPloyData:      "Bancos e mensageria",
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
	if !m.profile.supportsWorkstation(m.osID) && !m.profile.supportsServer(m.osID) {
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
	var visible []menuItem
	for _, item := range screenItems(m.screen, m.profile) {
		if !m.menuItemAvailable(item) {
			continue
		}
		if reason := m.dependencyBlock(item); reason != "" {
			item.disabled = true
			item.desc = reason
		}
		visible = append(visible, item)
	}
	return visible
}

func (m model) menuItemAvailable(item menuItem) bool {
	if item.quit {
		return true
	}
	if item.action != "" {
		return m.profile.supportsMenuAction(m.osID, item.action)
	}
	if item.goTo != screenMain {
		for _, child := range screenItems(item.goTo, m.profile) {
			if m.menuItemAvailable(child) {
				return true
			}
		}
	}
	return false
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
