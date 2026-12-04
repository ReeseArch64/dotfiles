# HomePloy — upgrade, migração e recuperação

## Estratégia

- **Upgrade no mesmo VPS:** se o provedor mantiver o disco, o IP e a instância, prefira redimensionamento no local. Antes, faça backup lógico/off-site e snapshot, se disponível. Depois, confira `lsblk`, `df -h`, RAM, serviços e o túnel. Se o disco tiver crescido mas a partição/sistema de arquivos não, siga o procedimento do provedor para o layout em uso; não faça resize no escuro.
- **Troca de VPS:** reconstrua o servidor a partir da release da CLI e restaure dados e configuração. Não copie `/var/lib/docker` entre hosts, nem importe estado do Swarm para uma instalação já iniciada. Use dumps ou a restauração suportada do Dokploy e preserve nomes de volumes, majors das imagens, roles, envs e segredos. Migração e atualização de major dos bancos são operações distintas.
- **HomeStack:** guarde backups criptografados fora do HomePloy, por conexão privada (ex.: repositório Restic via SFTP sobre WireGuard). Não monte armazenamento remoto como diretório ativo do PostgreSQL/MySQL/Redis. Mantenha uma cópia independente e a chave de restauração fora dos dois servidores. Como ponto de partida, faça cópias diárias e antes de mudanças, com retenção definida por projeto; teste uma restauração em ambiente isolado antes de depender dela.

## Inventário de backup

| Componente | O que salvar |
|---|---|
| Dokploy | Backup/restauração suportados da plataforma e inventário de projetos, imagens/digests, domínios, variáveis, chaves e conexões; preservar `/etc/dokploy` conforme a versão, com as permissões. |
| PostgreSQL | `pg_dump -Fc` por banco, mais `pg_dumpall --globals-only` para roles e privilégios, ou backup nativo equivalente. Testar a ordem de restauração dos papéis e das bases. |
| MySQL | Dumps por banco, com rotinas, eventos e gatilhos necessários; registrar e restaurar grants/usuários separadamente. `--single-transaction` é apropriado para tabelas InnoDB; impeça DDL durante a cópia e planeje parada para outras engines. |
| RabbitMQ | Definições, vhosts, permissões e políticas. Exportar definições **não** salva mensagens. Drene filas ou planeje backup frio do volume com o node name/cookie e a mesma versão; valide o reprocessamento de mensagens. |
| Redis | Se só for cache, reconstrua. Se tiver estado, pare clientes escritores e capture de forma consistente o volume `/data`, incluindo AOF/RDB e a política de ACL. |
| CloudBeaver e Mailpit | Workspace/volumes com os serviços parados quando não houver ferramenta de backup consistente. Verifique se e-mails de teste realmente precisam ser retidos. |
| Infraestrutura | Configuração privada do HomePloy sob `$XDG_CONFIG_HOME/dotfiles/homeploy` (padrão `~/.config`), regras Access, ingressos, DNS, compose de cada app e inventário de volumes. Não registre tokens em Git. |

## Transição do Compose avulso da v1.45.0

A v1.45.0 subia esses serviços diretamente no Docker. Para adotá-los no Dokploy, faça backup consistente, pare os backends e o serviço antigo e liste seus contêineres pelo label do projeto (ex.: `docker ps -a --filter label=com.docker.compose.project=homeploy-postgresql`). Remova somente os contêineres antigos após conferir o backup; **não apague volumes nem use `down -v`**. Preserve `credentials.env`. Depois cadastre pela CLI e faça Deploy pelo Dokploy: o Compose novo usa o mesmo volume externo e o mesmo nome de rede/DNS. Valide um serviço por vez. Não migre o `cloudflared`, que continua fora do painel.

## Passos de troca

1. Provisione Ubuntu novo, com `homeploy` no hostname e firewall do provedor fechando acesso direto. Instale a mesma release, Docker e Dokploy. Use origens/domínios temporários protegidos ou um túnel separado de teste; **não conecte a VPS nova ao túnel ativo enquanto ambas responderem a tráfego de produção**. Dois conectores ativos do mesmo túnel podem dividir tráfego entre hosts.
2. Restaure os dados no destino em ambiente isolado e valide volumes, credentials, logins por projeto e o acesso externo sem portas de banco abertas. Se restaurar dados em volumes existentes, restaure também os respectivos `credentials.env` antes de subir pelo menu. Teste autenticação, uma leitura e uma escrita controlada em cada API, mensagens, backups e restauração. Mantenha dados reais fora de demos de clientes.
3. Combine janela de manutenção. Pare deploys, escritores e produtores. Faça o backup final, confirme integridade, restaure e verifique o estado. Mude o ingress/DNS para o túnel novo ou pare o conector antigo antes de ativar o novo com o token do túnel existente. Verifique Access, TLS e funcionamento antes de liberar escritas.
4. Para voltar, primeiro suspenda escritas novamente. Se o servidor novo já recebeu alterações, reconcilie ou restaure essas alterações antes de retornar ao antigo. Nunca mantenha os dois aceitando escritas em paralelo. Mantenha a VPS antiga desligada ou isolada durante a janela de retorno e só descarte após validação e autorização.

Para demos temporárias, registre dono, domínio, recursos e data de expiração de cada implantação. Ao encerrar, desative o domínio e o deploy, revogue credenciais e acessos, e apague ou retenha volumes conforme a política combinada com o cliente.
