# mcfly

Simple auto-stopping Minecraft server on fly.io using PaperMC.

```sh
fly volume create -r fra minecraft_data --yes
fly fly ips allocate-v4 -a mcfly --yes
fly deploy
```
