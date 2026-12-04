# Excalidraw no HomeProd

Abra [excalidraw.reesearch64.com](https://excalidraw.reesearch64.com) no seu computador. O Cloudflare Access autoriza `dev@reesearch64.com` e exige MFA. Este Compose serve o editor; não configura colaboração em tempo real nem armazenamento de desenhos no servidor. Exporte os desenhos que quiser preservar.

O Excalidraw usa a rede Docker existente `homeprod-kuma_default`, sem publicar portas no host. O túnel Cloudflare `homeprod` encaminha somente esse hostname para `http://excalidraw:80` e valida o JWT da aplicação Access correspondente. As regras existentes do túnel são mantidas. O Portainer permanece em túnel e rede próprios.

Na VPS, o Compose fica em `~/services/homeprod-excalidraw/compose.yaml`. Para reaplicar:

```sh
cd ~/services/homeprod-excalidraw
docker compose --env-file /dev/null up -d
```

A rede precisa existir antes da subida; o projeto do Kuma a cria. Se precisar remover a rede do Kuma, pare antes os contêineres que a compartilham. Não remova os volumes do Kuma.
