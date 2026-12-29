# Paperclip no HomeOffice

O HomeOffice é o escritório virtual na VPS Arch. A máquina é reconhecida pelo hostname com `homeoffice` (por exemplo, `homeoffice-alan`).

## Ordem

A VPS precisa ser Linux amd64. Cada conta instala a própria CLI:

```sh
curl -fsSL https://raw.githubusercontent.com/ReeseArch64/dotfiles/main/install.sh | sh
```

Como `root`, na VPS nova:

1. `hostnamectl set-hostname homeoffice`.
2. Instale a CLI e rode `~/.local/bin/dotfiles packages`: atualiza o Arch e instala `base-devel`, `curl`, `wget`, `git` e `sudo`.
3. Reinicie a VPS, para usar o kernel atualizado, e rode `~/.local/bin/dotfiles user`: cria `alsgy`, define a senha e habilita o sudo.

Entre por SSH como `alsgy`, ainda com senha, e instale a CLI para essa conta:

4. `dotfiles ssh`: acesso por chave. Teste em outro terminal antes de confirmar o bloqueio de `root` e de senha.
5. `dotfiles firewall`: libera para entrada apenas o SSH. Mantenha a sessão aberta e o console do provedor disponível.
6. `dotfiles docker` e `dotfiles enable-docker`. Reabra a sessão SSH para entrar no grupo `docker`.
7. `dotfiles paperclip`: sobe o Paperclip e o `cloudflared` no mesmo Compose, sem publicar portas.

Opcionais: `dotfiles ssh-key` (identidade de saída `~/.ssh/id_homeoffice`), `dotfiles gpg`, `dotfiles git`, `dotfiles mise` e `dotfiles login cf`.

## Na Cloudflare

A CLI não cria tunnel, DNS nem Access. Antes do passo 7:

- Tunnel `homeoffice`, com uma única rota: `homeoffice.reesearch64.com` para `http://paperclip:3100`, seguida de `http_status:404`.
- CNAME com proxy de `homeoffice.reesearch64.com` para o tunnel.
- Aplicação do Access para `homeoffice.reesearch64.com`, com MFA, e validação do JWT no tunnel.

A ação pede o token do conector sem eco e o guarda em `~/.config/dotfiles/paperclip/cloudflared.token`, com modo `0600`. Sem o redirecionamento para essa aplicação do Access, nada é iniciado.

## Primeiro acesso

```sh
docker exec --user node --workdir /app homeoffice-paperclip-paperclip-1 \
  pnpm paperclipai auth bootstrap-ceo --config /etc/paperclip-bootstrap.json --expires-hours 1
```

O volume `homeoffice-paperclip_data` e o arquivo `paperclip.env` precisam de cópia cifrada fora da VPS. Não use `down -v`.

## Conferência

- O SSH recusa `root` e senha; de fora, só a porta SSH responde.
- Após reiniciar, `sudo ufw status` mostra o UFW ativo, `docker ps` mostra os dois contêineres e o domínio pede o login do Access.
