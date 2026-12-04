# Obsidian Sync no HomeProd

No HomeProd (Arch Linux), abra **Sistema Operacional → Servidor → Configurar Obsidian Sync** ou rode `dotfiles --homeprod setup-obsidian-sync` como seu usuário normal.

A CLI instala o Obsidian Headless `0.0.14` via npm em `~/.local/opt/obsidian-headless` e fixa o Node `26.13.1` via Mise sem mudar o Node padrão. Ela valida o módulo SQLite nativo antes de iniciar o serviço. A instalação via `mise exec npm:obsidian-headless -- ob` é separada e não é usada por este serviço.

Se `~/vaults/obsidian` já estiver vinculado, a CLI mantém o vault e suas configurações. Caso contrário, o Obsidian pede login no terminal, lista os vaults remotos e permite escolher um para vincular à pasta local. Se for solicitada, informe a senha de criptografia do vault no próprio cliente. Novos vínculos são bidirecionais: alterações e deleções podem se propagar nos dois sentidos. A CLI não recebe nem grava senhas.

A unidade de usuário `obsidian-sync.service` roda em modo contínuo e reinicia se o processo sair. A CLI verifica `Linger=yes` e, se necessário, pede `sudo` no terminal para ativá-lo. Sem *linger*, o serviço pode parar ao sair do SSH ou não iniciar no boot. Se você não concluiu o `sudo`, pode ativá-lo depois com `sudo loginctl enable-linger "$USER"`.

```sh
systemctl --user status obsidian-sync.service
loginctl show-user "$USER" -p Linger
journalctl --user -u obsidian-sync.service -b
```

Para verificar a sincronização de ponta a ponta, crie uma nota descartável no outro dispositivo e aguarde ela aparecer em `~/vaults/obsidian`. Não rode outra instância de `ob sync` no mesmo vault enquanto o serviço estiver ativo. A configuração não publica nenhuma porta e não compartilha o vault com o Paperclip.
