# Paperclip no HomeOffice

O HomeOffice é o escritório virtual na VPS Arch. A máquina é reconhecida pelo hostname com `homeoffice` (por exemplo, `homeoffice-alan`).

## Ordem

1. `dotfiles ssh` e `dotfiles ssh-key`: acesso por chave e identidade de saída `~/.ssh/id_homeoffice`.
2. `dotfiles gpg` e `dotfiles git`: chave de assinatura e configuração do Git.
3. `dotfiles mise` e `dotfiles login cf`: Node, gitleaks e a CLI da Cloudflare.
4. `dotfiles docker` e `dotfiles enable-docker`. Reabra a sessão SSH para entrar no grupo `docker`.
5. `dotfiles paperclip`: sobe o Paperclip e o `cloudflared` no mesmo Compose, sem publicar portas.

## Na Cloudflare

A CLI não cria tunnel, DNS nem Access. Antes do passo 5:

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
