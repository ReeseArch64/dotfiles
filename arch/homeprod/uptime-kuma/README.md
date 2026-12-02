# Uptime Kuma no HomeProd

O Kuma monitora serviços externos. A porta do painel fica ligada apenas a `127.0.0.1:3001`, e o conector Cloudflare se comunica com o Kuma pela rede privada do Compose. Não é preciso abrir portas no UFW.

## Subir pela CLI

1. Se necessário, execute **Programação → Docker → Configurar Docker** e reabra a sessão SSH para carregar o grupo `docker`. A ação do Kuma exige acesso ao Docker local e Docker Engine 28 ou mais novo.
2. Execute **Programação → Docker → Subir Uptime Kuma e Cloudflare Tunnel**. Não é preciso copiar arquivos, criar um projeto Compose nem trocar de diretório. A CLI verifica se o hostname redireciona para o Cloudflare Access, usa o Compose embutido e exibe o estado dos contêineres.
3. Abra [uptime.reesearch64.com](https://uptime.reesearch64.com), passe pelo Cloudflare Access e crie a conta administrativa do Kuma na primeira visita. Use o painel para gerir monitores e alertas; use `lazydocker` via SSH para acompanhar os contêineres.

O túnel deve estar previamente configurado no Cloudflare, com origem `http://uptime-kuma:3001`, DNS do hostname e uma política privada no Cloudflare Access. A CLI não cria o túnel nem muda o DNS ou a política. Ela guarda o token em `~/.config/dotfiles/uptime-kuma/cloudflared.token` (ou sob `$XDG_CONFIG_HOME`), com permissão `0600`. Se o token da stack anterior estiver em `~/services/homeprod-kuma/secrets/cloudflared.token`, a CLI reaproveita uma cópia sem alterar os arquivos antigos; senão, pede o token do conector sem eco. O token não é passado como argumento, variável de ambiente ou configuração em Git.

A ação pode ser repetida. O projeto é `homeprod-kuma` e o volume `homeprod-kuma_kuma-data` preserva a base SQLite, usuários, monitores e notificações. Trate o volume e os backups como sensíveis. Pare o Kuma antes de copiar o volume para um backup consistente, proteja a cópia e não remova o volume ao recriar os contêineres. As imagens são fixadas por versão e digest no [Compose embutido](../../../cli/assets/homeprod-kuma.compose.yaml).

## Acesso por SSH

Caso precise diagnosticar o painel sem passar pelo Cloudflare, rode no seu computador:

```sh
ssh -NT -o ExitOnForwardFailure=yes -L 127.0.0.1:3001:127.0.0.1:3001 alsgy@ENDERECO_DA_VPS
```

Com o túnel SSH aberto, use `http://127.0.0.1:3001`. Se a porta local 3001 estiver ocupada, use 13001 no lado local do túnel.
