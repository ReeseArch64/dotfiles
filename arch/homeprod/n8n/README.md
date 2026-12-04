# n8n no HomeProd

Abra [n8n.reesearch64.com](https://n8n.reesearch64.com) no seu computador e entre no Cloudflare Access com `dev@reesearch64.com` e MFA. Na primeira visita, crie a conta de administrador do próprio n8n. O editor e os webhooks ficam atrás da mesma política privada; não existe domínio de webhooks público.

O Compose fica em `~/services/homeprod-n8n/compose.yaml`. Ele usa a rede Docker `homeprod-n8n-ingress`, compartilhada somente com o conector do Uptime Kuma. O túnel remoto `homeprod` encaminha `n8n.reesearch64.com` para `http://n8n:5678`, exige JWT do Access no conector e preserva os outros ingressos. Nenhuma porta do n8n é publicada no host.

```sh
cd ~/services/homeprod-n8n
docker compose --env-file /dev/null up -d
```

Se uma versão antiga da CLI recriar o contêiner do Kuma sem a rede do n8n, reconecte-o sem reiniciar os serviços:

```sh
docker network connect homeprod-n8n-ingress homeprod-kuma-cloudflared-1
```

O SQLite, os workflows e as configurações ficam no volume `homeprod-n8n_n8n-data`. A chave de criptografia fica no arquivo `~/services/homeprod-n8n/encryption-key` (`0600`) e é montada como secret. Para migrar, pare o n8n antes de copiar o volume e guarde uma cópia criptografada do volume **e** da chave fora da VPS. Não gere outra chave para o banco existente. O Compose configura a limpeza de execuções para 7 dias ou 5.000 registros, o que for atingido primeiro. Nenhuma rotina automática de backup está configurada.
