# Portainer no HomeProd

Na VPS Arch, use **Programação → Docker → Subir Portainer e Cloudflare Tunnel**. Depois, abra [portainer.reesearch64.com](https://portainer.reesearch64.com) no navegador do seu computador. O Cloudflare Access autoriza `dev@reesearch64.com` e exige biometria ou chave de segurança. O Portainer também tem seu próprio login.

Na primeira visita, crie a conta administrativa do Portainer. Se a tela pedir o *setup token*, consulte-o na sua sessão SSH, sem compartilhá-lo:

```sh
docker logs --tail 50 homeprod-portainer-portainer-1 2>&1 | grep -i 'setup.token'
```

Se o primeiro acesso expirou, execute `docker restart homeprod-portainer-portainer-1` na VPS e use o token gerado após o reinício, caso solicitado.

## Configuração da stack

- A CLI usa o Docker local (Engine 28 ou mais recente), o [Compose embutido](../../../cli/assets/homeprod-portainer.compose.yaml) e o projeto `homeprod-portainer`. O volume `homeprod-portainer_portainer-data` preserva os dados existentes. Inclua-o nos backups; não use `down -v`.
- O painel administra o socket Docker (equivalente a root na VPS). A única publicação direta é `127.0.0.1:9443`. Não abra essa porta no firewall. Apenas o conector dedicado e o Portainer compartilham a rede privada do projeto.
- O DNS e a aplicação Access são administrados na Cloudflare, não pela CLI. O CNAME com proxy aponta para o túnel `homeprod-portainer`. Seu único ingresso público é `portainer.reesearch64.com` → `https://portainer:9443`; os demais nomes recebem `404`. No conector, exija a validação do JWT para o identificador da aplicação Portainer. A exceção `noTLSVerify` vale apenas para o certificado autoassinado no trecho local à VPS; o navegador usa o HTTPS público normal da Cloudflare.
- A CLI exige o redirecionamento para a aplicação no Access antes de iniciar. Ela reutiliza o token dedicado em `~/.config/dotfiles/portainer/cloudflared.token` (ou sob `$XDG_CONFIG_HOME`), com modo `0600`. Se não houver token, pede-o sem eco. Nunca use o token do Kuma ou salve um token no Git.
