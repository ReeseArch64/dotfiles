# Uptime Kuma no HomeProd

O Kuma monitora serviços externos. O painel fica ligado apenas a `127.0.0.1:3001` na VPS; não é preciso abrir portas no UFW. Use o acesso por SSH ou o túnel Cloudflare protegido pelo Access. Use Docker Engine 28 ou mais novo: versões anteriores têm uma limitação conhecida na publicação em loopback que pode permitir acesso por outras máquinas no mesmo segmento de rede.

## Subir e acessar

Na CLI do HomeProd, use **Programação → Docker → Configurar Docker**. Para uma instalação já preparada, **Iniciar e habilitar Docker** corrige a ativação no boot e a associação ao grupo `docker`. Abra outra sessão SSH para que o grupo passe a valer. Copie o `compose.yaml` para um diretório dedicado na VPS e confira a versão:

```sh
sudo docker version --format '{{.Server.Version}}'
```

Se o Docker Engine for 28 ou mais novo, suba a stack:

```sh
sudo docker compose config --quiet
sudo docker compose up -d
sudo docker compose ps
```

O `ps` deve mostrar `127.0.0.1:3001->3001/tcp`, nunca `0.0.0.0:3001` ou `[::]:3001`.

No seu computador, crie o túnel SSH e deixe o comando aberto enquanto usa o painel:

```sh
ssh -NT -o ExitOnForwardFailure=yes -L 127.0.0.1:3001:127.0.0.1:3001 alsgy@ENDERECO_DA_VPS
```

Abra `http://127.0.0.1:3001` e crie a conta administrativa com senha forte. Se a porta 3001 já estiver em uso no seu computador, use 13001 no lado local do túnel e abra `http://127.0.0.1:13001`.

## Cloudflare Tunnel

O arquivo `compose.tunnel.yaml` adiciona o `cloudflared` na rede privada do Compose, sem portas publicadas. Na rota do túnel, use `http://uptime-kuma:3001` como origem e preserve a validação de tokens do Cloudflare Access. Restrinja o aplicativo Access ao e-mail autorizado antes de iniciar o conector. Não use a rede do host nem wildcard no DNS.

No diretório da stack, crie uma `.env` somente com `KUMA_TUNNEL_UID` e `KUMA_TUNNEL_GID`, usando os valores de `id -u` e `id -g` do dono do token. Guarde o token do túnel gerenciado remotamente em `secrets/cloudflared.token` (diretório `0700`, arquivo `0600`). O Compose monta o token como arquivo; não o passe por argumento ou variável e não o copie para o Git.

```sh
sudo docker compose -f compose.yaml -f compose.tunnel.yaml config --quiet
sudo docker compose -f compose.yaml -f compose.tunnel.yaml up -d
sudo docker compose -f compose.yaml -f compose.tunnel.yaml ps
```

Em uma sessão de navegador sem login, `https://uptime.reesearch64.com` deve pedir autenticação no Cloudflare Access, nunca exibir diretamente o painel. As rotas do mesmo túnel que ainda apontam para `127.0.0.1` do conector não acessam serviços do host.

## Dados e gestão

- O volume `homeprod-kuma_kuma-data` conserva a base SQLite, usuários, monitores e configurações de notificações. Trate o volume e seus backups como sensíveis: podem conter URLs privadas, cabeçalhos e tokens. Não coloque credenciais no Compose nem no Git; configure-as pela interface e guarde os backups criptografados. Para copiar o volume de forma consistente, pare o Kuma durante o backup. `docker compose down -v` apaga o volume.
- A imagem oficial está fixada por versão e digest; atualize os dois deliberadamente, com backup antes de recriar o contêiner. O Kuma não tem acesso ao socket do Docker.
- Gerencie monitores e alertas pelo painel do Kuma e contêineres pelo `lazydocker` em SSH. Para ver a stack com o túnel, execute `lazydocker -f compose.yaml -f compose.tunnel.yaml` no diretório da stack. O grupo `docker` equivale a acesso administrativo; não o conceda a usuários que não administram a VPS. Não exponha uma página de status por padrão.
