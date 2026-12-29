# ReeseArch64 Dotfiles

A CLI identifica a máquina pelo hostname e mostra o ambiente e o autor no menu.

| Identificador | Ambiente | Chave SSH |
| --- | --- | --- |
| `desktop` | CachyOS · Niri · Noctalia Shell | `~/.ssh/id_desktop` |
| `laptop` | Omarchy · Hyprland | `~/.ssh/id_laptop` |
| `homelab` | Ubuntu | |
| `homeprod` | Arch Linux (VPS); SSH, firewall e swap também em Ubuntu | `~/.ssh/id_homeprod` (saída no Arch) |
| `homeoffice` | Arch Linux (VPS) | `~/.ssh/id_homeoffice` (saída) |
| `homeploy` | Ubuntu (VPS de deploy) | Chaves autorizadas do administrador |

O identificador pode aparecer como parte do hostname separada por hífen, como em `desktop-alan`. A CLI ignora maiúsculas e minúsculas. Nomes sem identificador ou com mais de um perfil aparecem como **Sem suporte**.

A CLI oculta ações incompatíveis e seções vazias. Os atalhos numéricos acompanham os itens visíveis. Uma ação compatível com dependência pendente ainda pode aparecer desabilitada com a explicação. O Desktop usa o conjunto de ferramentas Pacman em CachyOS/Arch; operações específicas do CachyOS, como migração de pastas e remoção de aplicativos pré-instalados, não aparecem no Arch.

O Laptop é um ambiente separado e exige o Omarchy (`ID=omarchy`). Como o Omarchy já gerencia o desktop, o tema, o terminal e o shell, o Laptop mostra somente Segurança (SSH, firewall e Proton Pass), Navegador Web, Programação (Git, Mise, Login das CLIs e Configurar Docker) e Agentes de IA (Pi Agent). Sistema Operacional e Programas ficam exclusivos do Desktop. Um hostname `laptop` em outra distribuição aparece como **Sem suporte**.

A CLI mostra o progresso, os resultados e os requisitos dentro dos menus. Ações que removem dados, movem pastas ou podem interromper o acesso pedem confirmação em um diálogo com **Cancelar** pré-selecionado. Use as setas e Enter para escolher. `sudo`, gerenciadores de pacotes, passphrases e logins externos ainda podem abrir seus próprios prompts no terminal.

## Segurança

Em Desktop e Laptop, **Segurança → SSH** oferece estas ações.

Cada dispositivo usa uma só chave SSH. A CLI reconhece como chave qualquer chave privada em `~/.ssh`, pelo cabeçalho `-----BEGIN ... PRIVATE KEY-----`, qualquer que seja o nome do arquivo. Uma chave que já existe é mantida com o nome que tem, como `~/.ssh/id_ed25519`. O nome do perfil (`id_desktop`, `id_laptop`) só é usado quando o dispositivo ainda não tem nenhuma chave. Se `~/.ssh` tiver mais de uma chave privada, **Configurar SSH** e **Criar chave SSH** param e pedem que você mantenha só a chave do dispositivo.

- **Configurar SSH** reaproveita a chave existente do dispositivo ou cria uma Ed25519 se não houver nenhuma. Instala um `~/.ssh/config` com a identidade única para qualquer destino. Guarda a configuração anterior em `/mnt/backups/dotfiles/SSH/config.backup-*`, sem transportar aliases por IP ou chaves diferentes por destino. Valida e habilita o servidor OpenSSH para o usuário atual, somente por chave pública e sem login como root. O servidor mantém a porta já configurada e guarda o `sshd_config` anterior em `/mnt/backups/dotfiles/SSHD/sshd-*/sshd_config`.
- **Criar chave SSH** gera somente o par local, e só quando o dispositivo ainda não tem chave. Com uma chave em `~/.ssh`, a ação fica bloqueada e mostra o nome da chave existente. A passphrase é informada ao OpenSSH no terminal.
- **Chaves autorizadas** reúne as ações de adicionar, visualizar e remover chaves públicas em `~/.ssh/authorized_keys`. Para autorizar um dispositivo, cole sua chave pública e confira o fingerprint. O IP de origem não é vinculado à chave.

**Configurar SSH** também habilita o socket do `ssh-agent` para o usuário. Depois de informar a passphrase no primeiro uso da chave, o OpenSSH pode reutilizá-la por 8 horas em outros terminais e destinos. Reiniciar ou encerrar o agente limpa o cache.

**Segurança → Firewall** valida o SSH antes de ativar o UFW. Bloqueia entrada por padrão, permite saída e limita novas conexões SSH à interface e à sub-rede IPv4 privada detectadas. Mantém as regras de outros serviços e recusa aplicar a configuração quando a sessão SSH atual está fora da LAN. Use o console local para a primeira configuração e teste uma nova conexão antes de encerrar a sessão atual.

**Segurança → Proton Pass** exige que o Firefox já esteja instalado e que exista o diretório `~/.config/mozilla`. Instala `proton-pass-cli-bin` pelo yay, prepara o yay se precisar e executa `pass-cli login` no terminal. Se o pacote já estiver instalado, a ação inicia o login novamente.

Desktop e Laptop podem acessar os servidores quando suas chaves públicas estiverem autorizadas.

Ao preparar um backup, a CLI garante que o usuário atual tenha acesso a `/mnt/backups` e aos subdiretórios usados pela ação. Usa `sudo` quando precisa corrigir a propriedade ou criar um diretório sem acesso de escrita no pai. Os backups da CLI são gravados em subpastas de `/mnt/backups/dotfiles`, com permissão `0700` para cada categoria.

## HomeOffice (VPS)

O HomeOffice é o escritório virtual em uma VPS Arch, reconhecida pelo hostname com `homeoffice`. O menu oferece só o básico: pacotes básicos, o usuário `alsgy`, SSH, firewall, GPG, Git, Mise (Node, gitleaks e a CLI da Cloudflare), Docker e o Paperclip com Cloudflare Tunnel próprio em `homeoffice.reesearch64.com`. Veja [a ordem de instalação e o que configurar na Cloudflare](arch/homeoffice/paperclip/README.md).

## HomeProd (VPS)

Em Arch Linux (`ID=arch`), abra **Sistema Operacional → Servidor → Preparar VPS** como root ou como administrador com `sudo`:

1. **Preparar VPS → Instalar pacotes básicos** atualiza o sistema com `pacman -Syu` e garante `base-devel`, `curl`, `wget`, `git` e `sudo`. Também instala as bibliotecas e fontes de que um Chrome headless precisa, como o do `agent-browser` usado pelo Pi para testar apps: `nss`, `nspr`, `at-spi2-core`, `libcups`, `libxkbcommon`, `alsa-lib`, `libxcomposite`, `libxdamage`, `libxfixes`, `libxrandr`, `libxtst`, `ttf-liberation`, `noto-fonts` e `noto-fonts-emoji`. Sem elas, o Chrome não abre, e sem fontes as páginas aparecem sem texto. **Configurar Pi Agent** instala no HomeProd os pacotes dessa lista que estiverem faltando.
2. **Preparar VPS → Configurar usuário alsgy** cria a conta local com `/home/alsgy` e Bash ou reutiliza a conta existente sem mudar o diretório pessoal. O `passwd` pede a senha diretamente no terminal, sem eco. A CLI valida e adiciona `/etc/sudoers.d/90-dotfiles-alsgy` com `sudo` por senha. Não sobrescreve regras existentes incompatíveis; o `/etc/sudoers` precisa incluir `/etc/sudoers.d`. A conta root não é alterada.

Antes de sair do root, abra uma sessão como `alsgy` (por exemplo, `su - alsgy` pelo console) e teste `sudo -v`. Execute a CLI como esse administrador para configurar a segurança. No HomeProd com Ubuntu, as ações de segurança e swap estão disponíveis; a preparação do Arch continua desabilitada.

3. **Segurança → Configurar SSH** instala OpenSSH quando necessário (`openssh` e `sshd.service` no Arch) e autoriza a chave pública Ed25519 fornecida, sem remover as chaves existentes do administrador. Em outra sessão, teste essa chave e execute `sudo -v` antes de confirmar. A CLI limita o login a esse administrador por chave pública, desabilita senha e login como root e preserva a porta em uso. A configuração anterior vai para `/mnt/backups/dotfiles/SSHD`. Configurações com blocos `Match`, inclusive em arquivos incluídos, exigem revisão manual.
4. **Segurança → Configurar Firewall** deve ser executado de uma sessão SSH na VPS, após configurar o SSH por chave. Com confirmação, o UFW permite de qualquer origem apenas a porta TCP da sessão, em IPv4 e IPv6 (requer `IPV6=yes`). Remove as outras regras de entrada e as regras de encaminhamento do UFW, nega entrada e encaminhamento por padrão e permite saída por padrão, preservando regras de saída explícitas. HTTP/HTTPS não são exceções. Se uma etapa de aplicação falhar, a CLI tenta restaurar a configuração anterior do UFW.

Mantenha a sessão original aberta e o console do provedor disponível. Teste uma nova conexão antes de sair. A CLI gerencia as regras de usuário e políticas padrão do UFW; confira separadamente o firewall do provedor, regras manuais de nftables/iptables (inclusive hooks do UFW) e portas publicadas por contêineres, que podem não passar pelas regras do UFW.

**Segurança → SSH → Chave SSH de saída** cria a identidade Ed25519 de saída em `~/.ssh/id_homeprod`, com `dev@reesearch64.com` como comentário, ou reaproveita a chave que já existe em `~/.ssh`. Em seguida aplica `~/.ssh/config` apontando para essa chave e habilita o `ssh-agent.socket` do usuário, que guarda a passphrase por 8 horas depois do primeiro uso. Sem esse arquivo, o OpenSSH só tenta os nomes padrão, como `id_ed25519`, e o GitHub recusa o `git clone` com `Permission denied (publickey)`. A ação não muda `authorized_keys`, e o `~/.ssh/config` anterior recebe backup em `/mnt/backups/dotfiles/SSH`. Cadastre somente o arquivo `id_homeprod.pub` no serviço de destino. Pela linha de comando: `dotfiles ssh-key`.

**Sistema Operacional → Servidor → Swap → Configurar swap** está disponível no HomeProd com Arch ou Ubuntu. A CLI usa 25% da RAM total, arredondado para cima em GiB inteiros, com mínimo de 1 GiB e máximo de 8 GiB. Uma VPS com 24 GiB fica com 6 GiB em `/swapfile-homeprod`. A ação pede confirmação, não configura hibernação e preserva outras swaps. Funciona em ext4 e XFS, exige que sobrem 4 GiB livres após criar o arquivo e registra a swap em `/etc/fstab` após ativá-la. O fstab anterior recebe backup em `/mnt/backups/dotfiles/Swap`.

No HomeProd com Arch, execute as demais ações como `alsgy`:

- **Sistema Operacional → Fish e Fastfetch:** aplica modelos para SSH. O Fish só exibe a saudação em sessões interativas e ativa o Mise se estiver instalado. O Fastfetch usa o Chafa externo para renderizar `~/.face` tanto na saudação quanto no comando manual, sem precisar do ImageMagick. Após atualizar a CLI, reaplique as duas ações para atualizar as configurações ativas.
- **Sistema Operacional → Servidor → Preparar VPS:** instala os pacotes básicos e oferece a preparação da conta administrativa. **Programas → Ferramentas de Terminal** instala `bat`, `jq`, `ripgrep`, `fd`, `fzf`, `ncdu`, `eza`, `btop`, `tmux` e `tree` pelo Pacman, sem AUR ou ferramentas gráficas.
- **Programação → Git, Mise e Login das CLIs:** usa `dev@reesearch64.com` no Git e preserva o nome e a assinatura existentes; instala a configuração completa do Mise e habilita os logins individuais. Os logins que oferecem modo remoto usam código de dispositivo ou link no computador local. Outros serviços podem exigir token ou configuração adicional; nenhum login é iniciado automaticamente na instalação.
- **Programação → Docker → Configurar Docker:** no HomeProd com Arch, instala Docker, Compose, Buildx e LazyDocker e configura `127.0.0.1` como endereço padrão de publicação. Após confirmação, cria o grupo `docker` se necessário, inicia `docker.service`, habilita-o no boot e adiciona o administrador atual ao grupo, que concede acesso equivalente a root. Abra uma nova sessão SSH para usar `docker` e `lazydocker` sem `sudo`. Se o daemon já estiver ativo ou habilitado e precisar de mudanças no `daemon.json`, a CLI pede revisão em vez de sobrescrever o arquivo. Revise as portas de contêineres existentes, pois eles podem voltar a rodar; o padrão `127.0.0.1` não impede publicações explícitas em outros endereços.
- **Programação → Docker → Iniciar e habilitar Docker:** repara a ativação no boot e o acesso pelo grupo `docker` sem reinstalar os pacotes nem reescrever a configuração. Se o Arch foi atualizado e os módulos do kernel em execução não existem mais, reinicie a VPS no kernel instalado antes de iniciar o Docker. Nenhuma das ações instala stacks, edita regras do UFW ou configura Cloudflare Tunnel.
- **Programação → Docker → Subir Uptime Kuma e Cloudflare Tunnel:** [inicia a stack privada com o túnel existente](arch/homeprod/uptime-kuma/README.md), sem copiar arquivos ou trocar de diretório. O painel fica protegido pelo Cloudflare Access e os contêineres podem ser geridos pelo LazyDocker.
- **Programação → Docker → Subir Portainer e Cloudflare Tunnel:** [inicia o painel privado de administração do Docker](arch/homeprod/portainer/README.md) em `portainer.reesearch64.com`, protegido pelo Cloudflare Access.
- **Programação → Docker → Subir Paperclip:** [inicia o orquestrador privado](arch/homeprod/paperclip/README.md) no túnel do Kuma. Executor e credenciais de trabalho são preparados separadamente.
- [Excalidraw](arch/homeprod/excalidraw/README.md): editor em `excalidraw.reesearch64.com`, no mesmo túnel do Kuma, sem publicar portas.
- [n8n](arch/homeprod/n8n/README.md): automações privadas em `n8n.reesearch64.com`, no túnel do Kuma e sem webhooks públicos.
- **Sistema Operacional → Servidor → Configurar Obsidian Sync:** [instala o Obsidian Headless e mantém um vault sincronizado após o boot](arch/homeprod/obsidian-sync/README.md).

### Hermes Agent — planejamento

O Hermes será uma secretária pessoal no HomeProd, acessível por mensagem direta no Slack. O projeto está em planejamento: o agente ainda não foi instalado e nenhuma rotina foi definida.

- **Slack:** app próprio, separado do Paperclip, autorizado apenas para o Slack Member ID do operador. Começar sem canais, DMs em grupo ou acesso a anexos. O [Socket Mode](https://github.com/NousResearch/hermes-agent/blob/v0.23.6/website/docs/user-guide/messaging/slack.md) usa uma conexão de saída; não precisa de porta pública, domínio, webhook ou mudanças no Cloudflare Access. Se o workspace for corporativo, validar a política de envio de dados ao provedor do modelo antes de conectá-lo.
- **HomeProd:** Docker Compose separado, com imagem oficial fixada por digest, dados persistentes e credenciais próprias. Não montar o socket do Docker, o diretório pessoal nem as credenciais do Paperclip.
- **Integrações:** manter Obsidian, e-mail, calendário, n8n e agendamentos desligados até escolher a primeira função. Se precisar do vault Cowork, liberar só a pasta necessária, não o vault inteiro.
- **Teste inicial, quando implementado:** confirmar resposta por DM do usuário autorizado, recusa de outro usuário e reconexão após reiniciar o serviço, sem publicar portas.

## HomePloy (Ubuntu)

O perfil `homeploy` agrupa Segurança, Sistema (incluindo o usuário `alsgy`) e Infraestrutura de deploy (Docker, Dokploy e Cloudflare Tunnel). Bancos e demais serviços são criados no painel do Dokploy. Veja o [guia de instalação e operação](ubuntu/homeploy/README.md) e o [plano de migração e recuperação](ubuntu/homeploy/MIGRACAO.md). Os menus incompatíveis ficam ocultos; dependências pendentes de ações compatíveis continuam visíveis com o motivo do bloqueio.

## Homelab

As ações são disponibilizadas pelo hostname `homelab` e executadas no Ubuntu por um administrador com `sudo`.

- **Segurança → SSH → Configurar SSH** instala OpenSSH pelo APT e reaproveita `ssh.socket` quando habilitado. Cole a chave pública Ed25519 e teste uma segunda conexão com a chave correspondente e `sudo -v`. Após confirmar o teste na CLI, a ação mantém a chave testada, exige autenticação por chave e bloqueia login como root. Ela valida a configuração antes de recarregar o serviço e guarda os arquivos anteriores em `/mnt/backups/dotfiles/SSH` e `/mnt/backups/dotfiles/SSHD`.
- **Segurança → Firewall → Configurar Firewall** instala e ativa o UFW. Permite todas as portas e protocolos de entrada pela interface da LAN IPv4 privada detectada, preserva as regras existentes e libera o IP e a porta da sessão SSH atual. Aplica a política padrão de negar entrada e permitir saída e restaura a configuração anterior se uma etapa falhar.
- **Sistema Operacional → Servidor → CasaOS → Instalar CasaOS** baixa o instalador oficial por HTTPS e, após validar o script, executa-o com `sudo`. A ação adiciona o administrador atual ao grupo `docker`. Abra uma nova sessão para que a associação ao grupo tenha efeito. [Instalação oficial do CasaOS](https://wiki.casaos.io/en/get-started)
- **Sistema Operacional → Servidor → DNS → Liberar porta 53 (DNS)** desativa o `DNSStubListener` do `systemd-resolved`, mantém a resolução via servidores DNS upstream e recusa drop-ins conflitantes. Se `resolv.conf` apontar para o stub, troca o link para o arquivo upstream. Em falha, restaura os arquivos alterados. [Configuração do systemd-resolved](https://www.freedesktop.org/software/systemd/man/latest/resolved.conf.html)
- **Sistema Operacional → Servidor → Swap → Configurar swap** ativa `/swapfile-homelab` com 2 GiB e registra a configuração em `/etc/fstab`. Funciona em ext4 e XFS, mantém outras swaps e reserva pelo menos 4 GiB livres ao criar o arquivo. [Manual de swapon](https://manpages.ubuntu.com/manpages/noble/man8/swapon.8.html)
- **Sistema Operacional → Fastfetch** aplica a configuração para SSH em `~/.config/fastfetch/config.jsonc` ou no diretório definido por `XDG_CONFIG_HOME`. Instala Chafa pelo APT e, se necessário, instala o pacote oficial do Fastfetch 2.70.0 com SHA-256 verificado. Usa a foto em `~/.face` ou copia a do repositório se estiver ausente. [Fastfetch 2.70.0](https://github.com/fastfetch-cli/fastfetch/releases/tag/2.70.0)
- **Sistema Operacional → Fish** instala o Fish pelo APT, aplica a configuração do servidor e confirma que `/usr/bin/fish` é o shell de login do usuário atual. Em seguida, prepara a saudação do Fastfetch, instala Bat e `bsdextrautils` e cria `~/.hushlogin`. Abra uma nova sessão SSH para entrar no Fish.
- **Programas → Ferramentas de Terminal** instala LazyDocker, `jq`, `ripgrep`, `fd-find`, `fzf`, `bat`, `git` e `ncdu`. Cria os links simbólicos `fd` e `bat` quando necessário, reaproveita o Docker existente e verifica o SHA-256 do LazyDocker 0.25.2 quando precisa baixá-lo. [LazyDocker 0.25.2](https://github.com/jesseduffield/lazydocker/releases/tag/v0.25.2)

As duas ações são implementadas em Go e guardam os arquivos substituídos em `/mnt/backups/dotfiles/DNS` e `/mnt/backups/dotfiles/Swap`.

## Sistema Operacional

**Sistema Operacional → Mouse personalizado** instala o tema FrierenBLZ em `~/.icons` e aplica `cachyos/niri/cfg/misc.kdl`. A ação exige o Niri instalado e que seu `config.kdl` inclua `cfg/misc.kdl`. Valida a configuração candidata com `niri validate`. Arquivos e temas substituídos recebem backups em `/mnt/backups/dotfiles/Niri`.

**Sistema Operacional → Papéis de parede** copia as imagens de `cachyos/wallpapers/` para `~/.wallpapers`. No Desktop, instala `desktop-4k.jpg`, `desktop-ultrawide.jpg` e `dual-monitor.jpg`. Quando a pasta existente é diferente, a ação guarda uma cópia em `/mnt/backups/dotfiles/Wallpapers` antes de substituí-la. A escolha da imagem de fundo é feita pelo ambiente gráfico.

No Desktop com CachyOS, **Sistema Operacional → Migrar pastas para /mnt/sdk** mostra os 27 links e pede confirmação antes de mover dados. A lista inclui `~/.local/share/mise` → `/mnt/sdk/Mise`, `~/go` → `/mnt/sdk/Go`, `~/.render` → `/mnt/sdk/Render` e `~/.maple` → `/mnt/sdk/Maple`. Em conflitos, os arquivos do home prevalecem e os originais são guardados em `/mnt/backups/dotfiles/SDK`. Feche os aplicativos que usam as pastas durante a migração. A CLI pede `sudo` ao preparar os diretórios de destino ou corrigir permissões de uma árvore inacessível.

No Desktop com CachyOS, **Sistema Operacional → Armazenamento e projetos → Migrar pastas para /mnt/storage** cria links para `Documents`, `Downloads`, `Pictures`, `Videos` e `Music`. A ação reutiliza os diretórios e os dados que já estão em `/mnt/storage`. Pastas reais com conteúdo na HOME são arquivadas em `/mnt/backups/dotfiles/Storage` antes de serem substituídas pelos links. Pastas vazias e links já corretos dispensam backup.

**Sistema Operacional → Armazenamento e projetos → Configurar ~/Projects** prepara `/mnt/workspaces` com permissão `0700` e cria o link `~/Projects` apontando para ele. Se o caminho já contiver um arquivo, um diretório ou um link para outro destino, a ação pede que o caminho seja liberado antes de continuar.

No Desktop, **Sistema Operacional → Niri** aplica regras, atalhos, animações, layout, autostart e demais arquivos do Dotfiles em `~/.config/niri` ou em `$XDG_CONFIG_HOME/niri`. A ação preserva `config.kdl`, `cfg/input.kdl`, `cfg/display.kdl` e os demais arquivos locais. Valida uma cópia da configuração local com os novos arquivos usando `niri validate` e guarda os arquivos substituídos em `/mnt/backups/dotfiles/Niri`. Para que o Niri carregue os arquivos, mantenha os includes correspondentes no seu `config.kdl`. A ação cria `~/Pictures/Screenshots`. [Configuração e validação do Niri](https://github.com/niri-wm/niri/wiki/Configuration%3A-Overview)

**Sistema Operacional → Fish → Configurar Fish** instala as dependências ausentes e aplica `~/.config/fish/config.fish`. A ação reaproveita o Mise disponível no `PATH` ou em `~/.local/bin`. Quando os pacotes específicos do CachyOS estão disponíveis, instala também a configuração de notificações e o utilitário de mirrors. A saudação usa o Fastfetch quando ele e sua configuração estiverem disponíveis.

**Sistema Operacional → Fastfetch → Configurar Fastfetch** instala `fastfetch` e `chafa` quando necessário. Usa a foto em `~/.face` ou copia a imagem do repositório se ainda não houver uma. Aplica `~/.config/fastfetch/config.jsonc` para que o comando `fastfetch` encontre a configuração e renderize a foto com Chafa.

As duas ações guardam a versão anterior em `/mnt/backups/dotfiles/Fish` ou `/mnt/backups/dotfiles/Fastfetch` quando o conteúdo muda.

Em **Sistema Operacional → Noctalia**, abra **Requisitos dos plugins** para ver o que está instalado ou pendente. **Aplicar configuração** fica bloqueada enquanto faltar algum plugin e copia `settings.toml` e `state.toml` de `cachyos/noctalia/` em `~/.local/state/noctalia`. Respeita as variáveis `NOCTALIA_STATE_HOME` e `XDG_STATE_HOME` e guarda os arquivos substituídos em `/mnt/backups/dotfiles/Noctalia`. Antes de aplicar, instale no Noctalia os plugins comunitários `androidconnect`, `github-activity`, `godot-provider`, `kuma-status`, `kumacat`, `pomodoro-heatmap`, `process-manager`, `proton-pass`, `shipyard`, `ufw` e `zed-provider`, além do plugin oficial `world_clock`. O papel de parede usa `~/.wallpapers/desktop-4k.jpg`, copiado pela ação **Papéis de parede**. [Configuração do Noctalia](https://docs.noctalia.dev/noctalia/configuration/)

## Programas

**Programas → Ferramentas Essenciais** instala `base-devel`, `curl`, `wget` e `rate-mirrors`.

**Programas → Ferramentas de Terminal** instala `bat`, `eza`, `btop`, `fzf`, `ripgrep`, `fd`, `jq`, `yq`, `zoxide`, `ncdu`, `tealdeer`, `wl-clipboard`, `atuin`, `starship`, `yazi`, `sshfs`, `glow` e `viddy`. A opção **Instalar yay** garante `git` e `base-devel` antes de clonar e compilar o pacote do AUR em `~/.aur/yay`, inclusive quando `~/.aur` aponta para `/mnt/sdk/Aur`. O instalador reutiliza o yay se ele já estiver disponível.

Em **Programas → Ferramentas de Terminal**, a instalação em lote também inclui `ffmpeg`, `mpv`, `yt-dlp`, `scrcpy`, `android-tools`, `hurl`, `hyperfine`, `just`, `cmake` e `ninja` pelo Pacman, e `ventoy`, `scc`, `usql-bin` e `mprocs` pelo yay.

**Instalar Posting** instala a versão 2 com `uv` e Python 3.13. A ação procura primeiro o `uv` instalado pelo Mise, inclusive sem ativação no shell, e depois um executável já disponível no sistema ou em `~/.local/bin`. Recorre ao Pacman quando o `uv` está ausente. **Instalar LunarVim** usa a versão 1.4 do editor com Neovim 0.9.5 pelo Mise e reaproveita essa versão quando já está instalada. Por padrão, os executáveis são disponibilizados em `~/.local/bin`. [Posting 2 e 3](https://posting.sh/guide/migrating/) · [Instalação do LunarVim](https://www.lunarvim.org/docs/installation)

**Programas → Drivers** instala os headers correspondentes aos kernels instalados, `base-devel` e os utilitários de diagnóstico `vulkan-tools` e `mesa-utils`. A CLI identifica o pacote de cada kernel pelo `vmlinuz` presente em `/usr/lib/modules`.

**Programas → Terminal → Instalar Kitty** instala o pacote `kitty` pelo Pacman.

No Desktop com CachyOS, **Programas → Aplicativos pré-instalados → Remover aplicativos** exige o Kitty instalado. Após confirmação, desinstala os pacotes encontrados entre `alacritty`, `meld` e `shelly` com `pacman -Rns`. A ação também apaga `~/.config/alacritty`, `~/.cache/alacritty`, `~/.config/meld`, `~/.local/share/meld` e `~/.cache/meld` quando existirem. [Manual do Pacman](https://man.archlinux.org/man/pacman.8.en#REMOVE_OPTIONS_(APPLY_TO_-R))

**Programas → Instalar ArtCraft Launcher** instala `artcraft-launcher-bin` pelo yay no Desktop. A CLI prepara o yay se precisar. [Pacote no AUR](https://aur.archlinux.org/packages/artcraft-launcher-bin)

**Programas → Instalar Termius** instala `termius-deb` pelo yay no Desktop. A CLI prepara o yay se precisar. Pela linha de comando: `dotfiles termius`. [Pacote no AUR](https://aur.archlinux.org/packages/termius-deb)

**Programas → Instalar Zed** instala o pacote `zed` do repositório oficial pelo Pacman. [Pacote do Zed no Arch Linux](https://archlinux.org/packages/extra/x86_64/zed/)

**Programas → Instalar Android Studio** instala a versão estável pelo yay. O pacote `android-studio` do AUR distribui o binário oficial do Google. [Pacote no AUR](https://aur.archlinux.org/packages/android-studio)

**Programas → Configurar Discord e BetterDiscord** instala o Discord Stable pelo Pacman e usa a CLI oficial do BetterDiscord, fornecida pelo pacote `bdcli-bin` do AUR. Se a instalação nativa ainda estiver ausente, a ação abre o Discord para inicializá-la. Encerre o Discord pela bandeja quando a CLI solicitar. A ação encontra a versão nativa mais recente, importa os temas, plugins e preferências de `cachyos/discord/BetterDiscord/` para `$XDG_CONFIG_HOME/BetterDiscord` (por padrão, `~/.config/BetterDiscord`) e guarda arquivos substituídos em `/mnt/backups/dotfiles/BetterDiscord`. [CLI oficial do BetterDiscord](https://github.com/BetterDiscord/cli)

**Programas → Configurar Obsidian** reaproveita o pacote `obsidian` se já estiver instalado ou instala `obsidian-bin` pelo yay. Aplica `appearance.json` e `snippets/noctalia.css` em `~/.obsidian`, preserva os demais arquivos do diretório e guarda as versões substituídas em `/mnt/backups/dotfiles/Obsidian`. [Pacote do Obsidian no AUR](https://aur.archlinux.org/packages/obsidian-bin)

**Programas → Configurar Turing Smart Screen** está disponível apenas no Desktop. Instala o pacote AUR, reutiliza o Python 3.13 do Mise quando disponível, prepara `~/.local/share/turing-screen-venv`, compila `pyamdgpuinfo` e aplica o tema Frieren. Guarda a configuração substituída em `/mnt/backups/dotfiles/Turing`. Após reconectar a tela e abrir uma nova sessão para carregar o grupo `turing-smart-screen`, inicie com `env PATH="$HOME/.local/share/turing-screen-venv/bin:$PATH" /usr/bin/turing-smart-screen main`. [Pacote da Turing no AUR](https://aur.archlinux.org/packages/turing-smart-screen-python)

## Programação

**Programação → Instalar Rust** reaproveita o Rustup disponível no `PATH` ou em `~/.cargo/bin` e usa o Pacman quando o executável está ausente. Seleciona a toolchain estável como padrão e verifica `rustc` e `cargo`. A ação roda como usuário normal.

**Programação → Instalar Android CLI** reaproveita o comando `android` quando já está disponível ou executa o instalador oficial do Google em `~/.local/bin/android`. O pacote `android-tools` continua disponível no lote de ferramentas de terminal. [Android CLI no Android Developers](https://developer.android.com/tools/agents/android-cli/download)

**Programação → Git → Configurar Git** instala `git`, `gnupg`, `lazygit`, `git-delta`, `git-lfs`, `neovim`, `openssh` e `git-ignore-bin`. O último pacote usa o yay, que a CLI prepara se estiver ausente. A ação aplica `~/.gitconfig`, `~/.gitattributes`, `~/.gitignore`, `~/.config/git/config` e `~/.config/lazygit/config.yml` (ou os mesmos caminhos em `$XDG_CONFIG_HOME`). Os arquivos substituídos recebem backup em `/mnt/backups/dotfiles/Git`. O delta mostra os diffs do `git diff`, `log` e `show`, do `git add -p` e do lazygit, que segue o tema claro ou escuro do terminal. Os conflitos usam o estilo `zdiff3`. O Git LFS já vem configurado: os hooks de cada repositório são criados no clone ou no primeiro `git lfs track`. [Delta](https://dandavison.github.io/delta/) · [Renderizadores de diff do lazygit](https://github.com/jesseduffield/lazygit/blob/master/docs/Custom_DiffRenderers.md)

O `~/.gitconfig` recebe a chave de assinatura em `user.signingkey` e habilita GPG para commits e tags. A CLI preserva a chave configurada se ela puder assinar, inclusive quando foi selecionada uma subchave ou a identidade Git mudou. Sem uma chave configurada utilizável, a CLI prioriza as chaves existentes com o e-mail da identidade Git e oferece as demais chaves utilizáveis se nenhuma corresponder. Se o chaveiro não tiver uma chave de assinatura utilizável, gera uma RSA de 4096 bits com senha e validade de dois anos e exibe a chave pública.

**Programação → Mise → Configurar Mise e instalar ferramentas** reaproveita o executável do Mise quando disponível e instala as dependências de compilação ausentes. Copia `cachyos/mise/mise.toml` para `~/.config/mise/config.toml` (ou `$XDG_CONFIG_HOME/mise/config.toml`), confia nesse arquivo e executa `mise install` como o usuário atual. A lista inclui as CLIs do GitHub (`gh`), do GitLab (`glab`), do Heroku (`heroku`), do Render (`render`), do Sentry (`sentry`) e do Linear (`linear`), além do `tgrep`, exigido pelas extensões do Pi, e do `gitleaks`, que os hooks de commit dos projetos usam para barrar segredos e pulam quando ele não está instalado. Uma configuração anterior recebe backup em `/mnt/backups/dotfiles/Mise` quando substituída. No Laptop, a configuração aplicada deixa de fora `awscli`, `gcloud`, `azure-cli`, `heroku`, Render, Maple, `firebase`, `npm:eas-cli`, `copilot` e `gemini`. Ferramentas que já estavam instaladas continuam no disco até serem removidas com `mise uninstall` ou `mise prune`.

No Desktop, o menu **Programação → Login das CLIs** inclui AWS, Google Cloud, Azure, Railway, GitHub, GitLab, Heroku, Render, Sentry, Linear, Firebase, Cloudflare CLI, Cloudflare Wrangler, Vercel, Neon e npm. No Laptop, o menu omite AWS, Google Cloud, Azure, Heroku, Render, Maple, Firebase, Expo (EAS), GitHub Copilot CLI e Gemini CLI. Cada submenu só habilita o login se encontrar o executável. A ação usa a versão ativa do Mise, a última versão instalada ou o executável disponível no `PATH`. O Linear usa a CLI `schpet/linear-cli` e, no Desktop e Laptop, armazena a chave pessoal no chaveiro do sistema. No HomeProd, `linear auth login --plaintext` dispensa o chaveiro: a ação pede confirmação antes de gravar as chaves no arquivo privado de credenciais do Linear, sem criptografia. Como alternativa sem salvar no arquivo, use `LINEAR_API_KEY` no ambiente do processo.

O Mise também instala Claude Code, Codex, Pi, GitHub Copilot CLI, Gemini CLI e Antigravity CLI. O menu de login tem opções para Claude Code, Codex, Copilot, Gemini e Antigravity. No Gemini, use `/auth` para escolher o método de autenticação e `/quit` para voltar ao menu.

O Mise instala o Maple (`maple`) e o Axiom (`axiom`). Em **Login das CLIs**, o Maple abre a autorização no navegador. O Axiom pede um token de acesso pessoal e o ID da organização no terminal.

O Mise instala a EAS CLI (`eas`) para os serviços do Expo. Em **Login das CLIs → Expo (EAS)**, o HomeProd usa `eas login --no-browser` para receber as credenciais no terminal; Desktop e Laptop mantêm o login pelo navegador. [Documentação da EAS CLI](https://docs.expo.dev/eas/cli/)

No HomeProd, **Login das CLIs → Neon** pede uma API key criada no [Console Neon](https://console.neon.tech/app/settings/api-keys). A CLI lê a chave sem eco e a envia pela entrada padrão, nunca como argumento, para o Neon salvar no perfil `DEFAULT`. A ação pede confirmação antes de substituir o perfil; não abre o navegador na VPS.

No HomeProd, **Login das CLIs → Firebase** usa `firebase login --no-localhost`. Mantenha o SSH aberto e abra o link no navegador do seu computador. Cole o código no prompt da VPS ou, se o Firebase exibir um comando para concluir o login, execute-o na VPS.

Nos perfis Desktop e Laptop, **Programação → Docker → Configurar Docker** instala `docker`, `docker-compose`, `docker-buildx`, `docker-machine`, `lazydocker`, `util-linux` e `xdg-utils` via Pacman. A ação valida e aplica `/etc/docker/daemon.json` com `data-root` em `/var/lib/docker` e `storage-driver` igual a `overlay2`. Quando substitui uma configuração, guarda uma cópia em `/mnt/backups/dotfiles/Docker/daemon.json.backup-*`. Habilita `docker.service` no boot e inicia o serviço se estiver parado. Um daemon já ativo usa a nova configuração no próximo reinício.

A ação fica bloqueada até o Firefox ser instalado. Ela adiciona o usuário ao grupo `docker`, define o Firefox como navegador padrão e inicia o login no Docker Hub quando ainda não há credenciais locais. Abra uma nova sessão para atualizar o grupo nos demais terminais.

No Desktop, **Programação → Docker → Ambiente Sandbox** instala Docker e Distrobox quando necessário e cria o contêiner `sandbox` com a imagem oficial do Arch Linux. A ação reaproveita um Docker acessível e um Distrobox com esse nome. Define Docker na configuração do Distrobox, preserva as outras opções e guarda uma cópia da configuração anterior em `/mnt/backups/dotfiles/Distrobox`. Se `~/.distroboxrc` existir, a ação usa esse arquivo devido à sua precedência. Para entrar, execute `distrobox enter sandbox`. O Distrobox compartilha o diretório pessoal com o contêiner. [Configuração do Distrobox](https://distrobox.it/#configure)

## Agentes de IA

No Desktop, Laptop e HomeProd Arch, **Agentes de IA → Pi Agent → Configurar Pi Agent** prepara o Pi, Bun, Node.js e o [tgrep](https://github.com/microsoft/tgrep) pelo Mise. O pacote `tgrep` das extensões troca a ferramenta `grep` do Pi pelo tgrep. Sem o executável no PATH, uma busca nunca retorna e a sessão do Pi trava. A ação aplica o `settings.json` de `cachyos/pi/agent/` em `~/.pi/agent`, ou em `PI_CODING_AGENT_DIR` se estiver definido, e instala ou atualiza os pacotes declarados com `pi update --extensions`. A escolha de tema fica a cargo do usuário. O arquivo substituído recebe backup em `/mnt/backups/dotfiles/Pi`. [Pacotes do Pi](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/packages.md)

**Agentes de IA → Configurar Ollama (AMD)** está disponível apenas no Desktop. Exige uma GPU com o driver `amdgpu`, o dispositivo `/dev/kfd` e uma montagem ativa em `/mnt/storage`. Reaproveita a instalação oficial com ROCm ou executa o instalador oficial quando ela está ausente. Se o Ollama veio do Pacman, instala `ollama-rocm` quando necessário. Os modelos ficam em `/mnt/storage/ollama/models` e a API escuta em `127.0.0.1:11434`. A ação guarda a configuração systemd substituída em `/mnt/backups/dotfiles/Ollama`. Modelos existentes em outros caminhos precisam ser movidos separadamente. [Ollama no Linux](https://docs.ollama.com/linux)

## Navegador Web

**Navegador Web → Instalar Firefox** instala `firefox` e `xdg-utils` pelo Pacman e define o Firefox como navegador padrão.

## Instalação

O instalador baixa a última release para Linux `amd64`, verifica o SHA-256 e instala o binário em `~/.local/bin`. Prepara `~/.dotfiles` e adiciona os arquivos Arch, CachyOS e Ubuntu que estiverem faltando. Também atualiza os modelos originais do Fish da série `1.7.x`, do Mise das versões `1.10` a `1.22` dos atalhos do Niri com Alacritty e do Fish/Fastfetch do HomeProd na versão `1.39.0`. O Go é necessário para compilar, e o OpenSSH é necessário ao gerar uma chave.

```sh
curl -fsSL https://raw.githubusercontent.com/ReeseArch64/dotfiles/main/install.sh | sh
~/.local/bin/dotfiles
```

### Comandos diretos

Toda ação do menu também roda sem abrir a interface, o que evita o atraso de redesenhar a TUI por SSH. `dotfiles list` mostra os comandos deste dispositivo, agrupados como no menu. Os verbos `install`, `setup`, `configure` e `run` são opcionais: `dotfiles install pi` é o mesmo que `dotfiles pi`.

```sh
dotfiles list          # comandos disponíveis neste dispositivo
dotfiles install pi    # Agentes de IA → Pi Agent → Configurar Pi Agent
dotfiles git           # Programação → Git → Configurar Git
dotfiles login         # lista os logins das CLIs
dotfiles login gh      # Programação → Login das CLIs → GitHub
```

Um comando só existe onde o item aparece no menu e passa pelas mesmas verificações, como exigir o SSH configurado antes do firewall. Os nomes vêm do menu: `ssh`, `ssh-key`, `keys add`, `firewall`, `firefox`, `git`, `mise`, `docker`, `pi`, `fish`, `kuma` e assim por diante.

## Desenvolvimento

- [cli/](cli/) contém o módulo Go da CLI.
- [arch/](arch/), [cachyos/](cachyos/) e [ubuntu/](ubuntu/) contêm as configurações e os recursos de cada sistema.

Execute `make test` para testar a CLI e `make cli` para compilar `bin/dotfiles`.
