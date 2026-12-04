# HomePloy — Ubuntu 24.04 LTS

Use um hostname como `homeploy-alan`. Entre com um usuário administrador normal (`sudo` disponível); execute `dotfiles` sem sudo. A CLI detecta o perfil pelo hostname e exige `ID=ubuntu`. As imagens são configuradas para a release Linux amd64; não há provisionamento automático de VPS, DNS ou políticas do Cloudflare.

## Preparação

1. **Segurança → SSH**: autorize a chave pública Ed25519 e teste outro login e `sudo -v` antes de confirmar o bloqueio de senhas e root. Mantenha o console de recuperação do provedor disponível. A CLI preserva outras chaves autorizadas já presentes nesse perfil.
2. **Segurança → Firewall**: na sessão SSH, prepare o UFW para permitir apenas a porta SSH de entrada. **No firewall do provedor**, bloqueie também as portas publicadas pelo Docker, nas duas famílias de IP, incluindo `80`, `443`, `3000` e as portas do Swarm (`2377/tcp`, `7946/tcp+udp`, `4789/udp`). O UFW por si só não garante o bloqueio de publicação Docker. Este desenho usa Cloudflare Tunnel, sem abrir as portas do proxy na Internet.
3. **Sistema Operacional**: configure Fish e Fastfetch separadamente. São reutilizados os modelos de terminal do Ubuntu. Fastfetch é opcional.
4. **Infraestrutura de deploy → Docker**: instala o Engine e o Compose V2 do Ubuntu quando necessário, habilita o serviço e concede acesso ao grupo `docker`, equivalente a root. Reconecte por SSH. Não dê esse grupo aos clientes.
5. **Infraestrutura de deploy → Dokploy**: somente em host novo, sem contêineres nem Swarm existente. A CLI verifica o SHA-256 do instalador oficial e fixa a versão do Dokploy. Para atualização, siga a documentação do Dokploy em vez de repetir a instalação inicial. Inicialize a conta do painel por `ssh -NT -L 127.0.0.1:3000:127.0.0.1:3000 usuario@VPS` e acesse `http://127.0.0.1:3000` no seu computador. Depois de validar o domínio protegido, desabilite a publicação direta de `3000` pelo painel.

## Serviços e rede

As ações de serviço da CLI cadastram um **Docker Compose → Raw** no ambiente padrão do projeto **HomePloy Infrastructure**, via API local do Dokploy. Gere uma API key em **Settings → API Keys** e informe-a no prompt sem eco. A chave não é salva e o fluxo funciona mesmo após desabilitar a porta de administração `3000` no host. Revise e clique em **Deploy** no Dokploy. Os serviços, seus logs e seu ciclo de vida ficam no painel; repetir o cadastro não sobrescreve os ajustes existentes. **Cloudflared é a única exceção**: a CLI mantém seu Compose fora do Dokploy para que o acesso ao painel não dependa de um deploy do próprio painel.

| Menu | Serviço | Endereço interno | Estado persistente |
|---|---|---|---|
| Bancos e mensageria | PostgreSQL 17 | `postgresql:5432` | `homeploy-postgresql_data` |
| Bancos e mensageria | MySQL 8.4 LTS | `mysql:3306` | `homeploy-mysql_data` |
| Bancos e mensageria | RabbitMQ | `rabbitmq:5672` (UI interna `15672`) | `homeploy-rabbitmq_data` |
| Bancos e mensageria | Redis | `redis:6379` | `homeploy-redis_data` |
| Serviços | CloudBeaver | `cloudbeaver:8978` | `homeploy-cloudbeaver_workspace` |
| Serviços | Mailpit (captura de e-mails de teste) | `mailpit:1025` (UI interna `8025`) | `homeploy-mailpit_data` |

Os Compose, definidos em [`cli/assets/homeploy/`](../../cli/assets/homeploy/), não publicam nenhuma porta no host. A CLI cria redes overlay internas e `attachable` no Swarm local. Anexe apenas os backends que precisam de bancos a `homeploy-data`, como rede externa na definição de cada app; mantenha também a rede de roteamento do Dokploy se a API precisar ser acessível. Cadastre um banco e usuário sem privilégios administrativos por projeto. No MySQL, o root é local ao contêiner. Use um vhost e usuário por projeto no RabbitMQ e ACLs ou outra instância do Redis quando precisar isolar clientes. CloudBeaver também tem uma rede de saída própria para baixar drivers JDBC, sem porta publicada. A rede compartilhada não isola aplicações entre si: não aceite código arbitrário, modo privilegiado, acesso ao Docker nem mounts do host.

Inicialize o administrador do CloudBeaver pelo domínio já protegido antes de conectar aplicações de teste. O Mailpit usa `homeploy-mail`, rede separada: anexe somente aplicações de teste que podem compartilhar a mesma caixa. Não ative relay nem capture dados reais.

As senhas administrativas iniciais são enviadas à aba **Environment** no Dokploy e guardadas localmente para restauração em `~/.config/dotfiles/homeploy/<serviço>/credentials.env` (ou sob `$XDG_CONFIG_HOME`), com modo `0600`; `docker inspect` pode expô-las a administradores do Docker. Não use essas contas nos backends e não cole os arquivos em tickets ou Git. Mudar o arquivo depois da inicialização **não** muda senhas já gravadas nos bancos. A CLI não gera uma nova senha se encontrar o volume existente sem o arquivo original. Os volumes persistentes são externos ao Compose do Dokploy. Se a v1.45.0 já iniciou serviços avulsos, siga [a transição sem perder volumes](MIGRACAO.md#transição-do-compose-avulso-da-v1450) antes de cadastrar.

## Um único conector Cloudflare

**Infraestrutura de deploy → Cloudflare Tunnel** ativa um conector remoto dedicado ao HomePloy (não o do HomeProd). Crie o túnel e as aplicações Access na Cloudflare antes de apontar DNS ou adicionar ingressos administrativos. A CLI pede o token sem eco e salva em `~/.config/dotfiles/homeploy/cloudflared/cloudflared.token` (`0600`). O conector usa as redes `dokploy-network` e `homeploy-admin`, mas não a rede dos bancos.

| Domínio (exemplo) | Origem no túnel | Proteção |
|---|---|---|
| `dokploy.reesearch64.com` | `http://dokploy:3000` | Cloudflare Access, somente o administrador com MFA |
| `cloudbeaver.reesearch64.com` | `http://cloudbeaver:8978` | Cloudflare Access e conta própria com escopo mínimo |
| `project1.reesearch64.com` (API) | `http://dokploy-traefik:80` | Domínio do backend no Dokploy e autenticação da própria API |

Configure o Traefik para aceitar os hostnames do túnel e teste a URL final sem redirecionamento em loop. Não dependa de desafio HTTP-01 no IP com o firewall fechado; o HTTPS público pode terminar no Cloudflare. Para os painéis, habilite também a validação do JWT do Access no ingresso do conector e termine a lista com `http_status:404`. Não exponha Mailpit, Redis, RabbitMQ, MySQL ou PostgreSQL.

### Exemplo: API `project1.reesearch64.com`

1. No Compose do backend em seu projeto Dokploy, anexe o serviço `api` a `homeploy-data` e configure suas credenciais específicas na aba **Environment**. Por exemplo:

   ```yaml
   services:
     api:
       image: registry.example/project1:1.0
       environment:
         SPRING_DATASOURCE_URL: jdbc:postgresql://postgresql:5432/project1
         SPRING_DATASOURCE_USERNAME: project1
         SPRING_DATASOURCE_PASSWORD: ${PROJECT1_DB_PASSWORD}
       networks: [data]
   networks:
     data:
       external: true
       name: homeploy-data
   ```

2. No Dokploy, adicione o domínio `project1.reesearch64.com` ao serviço `api` e à **porta do contêiner** (por exemplo, `8080` para Spring Boot). Não declare `ports:`. O Dokploy conecta esse backend à rede de roteamento do Traefik. Desative redirecionamento/ACME no Traefik para essa rota quando o HTTPS já terminar na Cloudflare e o origin for HTTP.
3. No túnel compartilhado, aponte o hostname público para `http://dokploy-traefik:80`, preservando o Host original. Crie/valide o CNAME com proxy para esse mesmo túnel. Não crie uma rota de túnel para os bancos. Para APIs de integração, prefira autenticação da própria aplicação; se exigir Access, use um fluxo de máquina, não um login interativo.

**FigCraft para clientes (pendente):** o [servidor oficial](https://github.com/storytold/figcraft/blob/v0.19.0/docs/server.md) oferece colaboração, não uma interface web por si só. Antes de integrá-lo ao HomePloy, defina se os clientes vão testar no navegador ou no aplicativo nativo e como receberão acesso somente aos seus projetos, com prazo e revogação. Nenhum serviço ou rota do FigCraft é criado pela CLI.

Para operar sem o menu, a rota é `dotfiles --homeploy <ação>` (por exemplo, `dotfiles --homeploy postgresql`). A política de expiração e a migração estão em [MIGRACAO.md](MIGRACAO.md).
