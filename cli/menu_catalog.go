package main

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
			{title: "Migrar pastas para /mnt/sdk", desc: "Mover dados e criar os links previstos para este perfil", action: "sdk-links"},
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
			{title: "Instalar Termius", desc: "Instalar termius-deb pelo yay", action: "install-termius"},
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
		paperclip := menuItem{title: "Subir Paperclip", desc: "Iniciar o orquestrador privado no túnel do Kuma", action: "setup-paperclip"}
		if device.prefix == "homeoffice" {
			paperclip = menuItem{title: "Subir Paperclip + Cloudflare Tunnel", desc: "Iniciar o Paperclip com túnel próprio", action: "setup-paperclip"}
		}
		return []menuItem{
			{title: "Configurar Docker", desc: "Instalar Docker e aplicar a configuração do ambiente", action: "setup-docker"},
			{title: "Ambiente Sandbox", desc: "Criar um Distrobox Arch Linux com Docker", action: "setup-distrobox"},
			{title: "Iniciar e habilitar Docker", desc: "Ativar o serviço no boot e restaurar acesso ao grupo docker", action: "enable-docker"},
			{title: "Subir Uptime Kuma e Cloudflare Tunnel", desc: "Iniciar a stack privada com o túnel já configurado", action: "setup-kuma"},
			{title: "Subir Portainer e Cloudflare Tunnel", desc: "Iniciar o painel privado de administração do Docker", action: "setup-portainer"},
			paperclip,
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
			{title: "Configurar Obsidian Sync", desc: "Sincronizar um vault continuamente, inclusive após reiniciar", action: "setup-obsidian-sync"},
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
			{title: "GPG", desc: "Criar ou reaproveitar a chave de assinatura", action: "setup-gpg"},
			{title: "Firewall", desc: firewallDesc, goTo: screenFirewall},
			{title: "Proton Pass", desc: "Instalar a CLI e iniciar o login", goTo: screenProtonPass},
		}
	case screenProtonPass:
		return []menuItem{{title: "Instalar e fazer login", desc: "Instalar a CLI e executar pass-cli login", action: "proton-pass"}}
	case screenSSH:
		key := menuItem{title: "Criar chave SSH", desc: "Gerar um par de chaves Ed25519", action: "generate"}
		if device.prefix == "homeprod" {
			key = menuItem{title: "Chave SSH de saída", desc: "Criar ou reaproveitar ~/.ssh/id_homeprod e aplicar ~/.ssh/config", action: "generate"}
		}
		if device.prefix == "homeoffice" {
			key = menuItem{title: "Chave SSH de saída", desc: "Criar ou reaproveitar ~/.ssh/id_homeoffice e aplicar ~/.ssh/config", action: "generate"}
		}
		return []menuItem{
			{title: "Configurar SSH", desc: "Configurar o acesso por chave pública", action: "configure"},
			key,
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
	case screenPloyInfra, screenPloyServices, screenPloyData:
		return homePloyMenuItems(page)
	case screenJob:
		return nil
	}
	if login, ok := miseLoginForScreen(page); ok {
		return []menuItem{{title: "Fazer login", desc: login.forProfile(device).commandLine(), action: "mise-login-" + login.argv[0]}}
	}
	return []menuItem{
		{title: "Sistema Operacional", desc: "Configurar o sistema e o terminal", goTo: screenSystem},
		{title: "Segurança", desc: "Configurar acesso e proteção do ambiente", goTo: screenSecurity},
		{title: "Navegador Web", desc: "Instalar e definir o Firefox como navegador padrão", goTo: screenWebBrowser},
		{title: "Programação", desc: "Configurar ferramentas de desenvolvimento", goTo: screenProgramming},
		{title: "Agentes de IA", desc: "Configurar agentes e ferramentas de IA", goTo: screenAIAgents},
		{title: screenTitles[screenPrograms], desc: "Instalar programas e ferramentas do ambiente", goTo: screenPrograms},
		{title: screenTitles[screenPloyInfra], desc: "Configurar Docker, Dokploy e Cloudflare Tunnel", goTo: screenPloyInfra},
		{title: screenTitles[screenPloyServices], desc: "Gerenciar bancos, mensageria e ferramentas de teste", goTo: screenPloyServices},
		{title: "Sair", desc: "Até a próxima!", quit: true},
	}
}
