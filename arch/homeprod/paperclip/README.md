# Paperclip no HomeProd

Use **Programação → Docker → Subir Paperclip**, ou `dotfiles --homeprod setup-paperclip`. Abra [paperclip.reesearch64.com](https://paperclip.reesearch64.com) no seu computador, autentique-se no Cloudflare Access (`dev@reesearch64.com`, MFA) e inicialize a conta administrativa do Paperclip. Se a tela inicial pedir um convite de administrador, gere-o **na sua sessão SSH** e abra o link no seu computador, depois de passar pelo Access:

```sh
docker exec --user node --workdir /app homeprod-paperclip-paperclip-1 \
  pnpm paperclipai auth bootstrap-ceo --config /etc/paperclip-bootstrap.json --expires-hours 1
```

Não compartilhe códigos, links de bootstrap nem tokens. Não crie agentes com credenciais de escrita antes de preparar o executor.

A CLI exige o redirecionamento para a aplicação Access correta. O túnel remoto `homeprod` encaminha esse hostname para `http://paperclip:3100` e exige o JWT dessa aplicação. Só o Paperclip e o `cloudflared` do Kuma usam a rede `homeprod-paperclip-ingress`. A ação do Kuma reconecta o conector automaticamente se o Paperclip estiver configurado. Não há porta do painel ou do banco publicada no host. O Portainer, n8n, Excalidraw e os outros ingressos não são alterados.

O Compose usa a imagem oficial do Paperclip fixada por versão/digest, a autenticação nativa e o PostgreSQL embutido. O volume `homeprod-paperclip_data` guarda `/paperclip`. As duas chaves da aplicação ficam em `~/.config/dotfiles/paperclip/paperclip.env` (ou sob `$XDG_CONFIG_HOME`), com modo `0600`. Guarde cópias criptografadas do volume e desse arquivo fora da VPS; pare o Paperclip para uma cópia consistente do PostgreSQL embutido. A CLI não gera novas chaves para um volume existente sem o arquivo original. Não use `down -v` nem publique os logs de bootstrap.

## Executor e credenciais: segunda etapa

A instalação base **não monta** o diretório pessoal, o Docker administrativo, as credenciais de `gh`, Codex e Claude, as chaves SSH/GPG ou o vault. A conta do executor ainda precisa ser provisionada com acesso administrativo inicial e as passphrases precisam ser cadastradas pelo operador, fora do chat. Não substitua isso removendo passphrases das chaves existentes ou entregando `/var/run/docker.sock` ao Paperclip.

1. **Docker rootless**: crie um usuário Unix dedicado sem `sudo` e sem grupo `docker`, com mapeamentos `subuid`/`subgid`. Provisione os [pré-requisitos do Docker rootless](https://docs.docker.com/engine/security/rootless/) compatíveis com Arch e habilite o user service no boot (`loginctl enable-linger` para essa conta). O executor deve recusar o socket administrativo. Verifique no daemon do executor que `docker info` reporta `rootless` antes de instalar a CLI `@devcontainers/cli` e executar qualquer `.devcontainer`.
2. **GitHub/Git**: inicie com um único repositório de teste. Se reaproveitar a sessão `gh` do operador, ela não fica limitada ao repositório pelo Paperclip; restrinja branches e merges no GitHub. Use a identidade Git `dev@reesearch64.com`. Crie worktrees em branches separadas e mantenha o worktree e o `.git` comum acessíveis no mesmo caminho absoluto para o executor. Revise mounts e scripts do devcontainer antes de iniciá-lo.
3. **SSH/GPG**: as chaves atuais continuam protegidas. Cadastre as passphrases uma vez por um canal local protegido no host. Disponibilize apenas os sockets de agentes restritos ao executor; não distribua os chaveiros completos. Configure inicialização autônoma com credenciais do sistema (se não houver TPM, root na VPS continua capaz de acessá-las) e teste cache expirado e reboot. Não coloque passphrases em `.env`, argumentos ou no painel. Sem essa configuração, a tarefa deve falhar em vez de pedir senha indefinidamente.
4. **Codex/Claude e memória**: autentique ou provisione a sessão no ambiente do executor, não no contêiner de controle. Valide reautenticação/renovação sem presumir que as sessões são portáveis. Monte somente a subpasta de memória do vault sincronizado, inicialmente em leitura; não entregue a conta do Obsidian aos agentes.
5. **Aceitação**: antes de liberar um projeto real, crie uma issue de teste, abra um worktree, suba um devcontainer no daemon rootless, execute Claude/Codex, verifique um commit GPG como **Verified** no GitHub e abra um PR sem merge. Repita após reiniciar a VPS, sem desbloqueio manual.
