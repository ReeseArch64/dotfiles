# HomePloy — Ubuntu 24.04 LTS com Dokploy

VPS Linux amd64 de deploy, reconhecida pelo hostname com `homeploy`. A CLI vai até o Dokploy: usuário, SSH, firewall, Docker, Dokploy e o Cloudflare Tunnel. Bancos, mensageria e aplicações são criados no painel. Não há provisionamento automático de VPS, DNS ou políticas da Cloudflare.

Cada conta instala a própria CLI:

```sh
curl -fsSL https://raw.githubusercontent.com/ReeseArch64/dotfiles/main/install.sh | sh
```

## 1. Proteger o root

Como `root` (ou o usuário do provedor, que roda o último comando com `sudo`):

1. `hostnamectl set-hostname homeploy`.
2. Instale a CLI e rode `~/.local/bin/dotfiles user`: cria `alsgy`, define a senha e habilita o sudo.

Entre por SSH como `alsgy` e instale a CLI para essa conta. Se a imagem recusar login por senha, instale antes a sua chave pública, a partir da conta do provedor:

```sh
sudo install -d -m 0700 -o alsgy -g alsgy /home/alsgy/.ssh
echo 'ssh-ed25519 SUA_CHAVE_PUBLICA' | sudo tee /home/alsgy/.ssh/authorized_keys
sudo chown alsgy:alsgy /home/alsgy/.ssh/authorized_keys
sudo chmod 600 /home/alsgy/.ssh/authorized_keys
```

3. `dotfiles ssh`: teste outro login e `sudo -v` antes de confirmar. Depois disso, `root` e senhas ficam bloqueados e só o `alsgy` entra, inclusive no lugar do usuário do provedor. Mantenha o console de recuperação disponível.
4. `dotfiles firewall`: o UFW libera para entrada apenas o SSH. **No firewall do provedor**, bloqueie também `80`, `443`, `3000`, `2377/tcp`, `7946/tcp+udp` e `4789/udp`, em IPv4 e IPv6, porque o Docker contorna o UFW.

5. `dotfiles swap`: cria `/swapfile-homeploy` com 25% da RAM, entre 1 e 8 GiB (6 GiB numa VPS de 24 GB), e registra no `/etc/fstab`. Uma swap que o provedor já tenha criado continua ativa. Confira com `swapon --show`.

`dotfiles fish` e `dotfiles fastfetch` são opcionais.

## 2. Dokploy

1. `dotfiles docker` e reconecte por SSH. O grupo `docker` equivale a root.
2. `dotfiles dokploy`: somente em host sem contêineres nem Swarm. A CLI confere o SHA-256 do instalador oficial e fixa a versão. Para atualizar, use o próprio Dokploy.
3. Abra `ssh -NT -L 127.0.0.1:3000:127.0.0.1:3000 alsgy@VPS`, acesse `http://127.0.0.1:3000`, crie o administrador e ative 2FA.

## 3. Cloudflare

Crie o tunnel do HomePloy, o DNS com proxy e as aplicações do Access antes de rodar `dotfiles cloudflared`, que pede o token do conector sem eco e o salva em `~/.config/dotfiles/homeploy/cloudflared/cloudflared.token` (`0600`). O conector usa só a `dokploy-network`.

Ingressos do tunnel, nesta ordem:

| Domínio e caminho | Origem | Proteção |
|---|---|---|
| `dokploy.reesearch64.com`, caminho `^/api/deploy/github$` | `http://dokploy:3000` | Sem validação de JWT: é o webhook do GitHub |
| `dokploy.reesearch64.com` | `http://dokploy:3000` | Access com MFA e validação do JWT no tunnel |
| `cloudbeaver.reesearch64.com` | endereço interno mostrado pelo Dokploy, porta `8978` | Access com MFA e validação do JWT |
| domínio de cada API | `http://dokploy-traefik:80` | Autenticação da própria API |
| demais | `http_status:404` | |

No Access, crie uma aplicação separada para `dokploy.reesearch64.com/api/deploy/github` com a política **Bypass**. O resto do painel continua exigindo login. O webhook é validado pelo Dokploy com o segredo do GitHub App.

Depois de validar o domínio protegido, desabilite a publicação direta da porta `3000`.

## 4. GitHub

1. Abra o painel **por `https://dokploy.reesearch64.com`**. O Dokploy grava no GitHub App o endereço que está no navegador; pelo `127.0.0.1`, o webhook não alcançaria a VPS.
2. Em **Settings → Git → Add provider → GitHub**, crie um app na conta `ReeseArch64` e outro na organização `reesearch64-org` (opção **Organization**). O app é privado e só se instala em quem o criou.
3. Instale cada app somente nos repositórios escolhidos.
4. Na aplicação, escolha o repositório e o branch `main` em **Settings → Source** e ligue **Autodeploy**. Faça um push e confira o deploy.

Se a entrega falhar (GitHub App → **Advanced → Recent Deliveries**), confira o Bypass do Access e o **Bot Fight Mode** da Cloudflare.

## 5. Serviços, criados no painel

Uma instância de cada, sem porta externa. Os projetos usam o endereço interno que o painel mostrar, na `dokploy-network`.

- **MySQL** e **Redis**: recurso de bancos do Dokploy. No MySQL, um banco e um usuário por projeto; no Redis, um usuário ACL e um prefixo de chaves por projeto.
- **RabbitMQ**: Compose, só interno, sem uso por enquanto.
- **CloudBeaver**: Compose, na `dokploy-network`, publicado apenas pelo tunnel.

As aplicações rodam nos próprios contêineres, configuradas no Dokploy. Não aceite código arbitrário, modo privilegiado, acesso ao Docker nem mounts do host.

Os backups são manuais por enquanto. Veja [o inventário e a recuperação](MIGRACAO.md).
