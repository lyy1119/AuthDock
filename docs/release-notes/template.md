## 下载与安装 / Download and install

Choose the archive for your operating system and architecture from Release
{{VERSION}}, plus the matching **AuthDock-{{VERSION}}-web-dist.tar.gz** for a
native deployment. Binary archives contain only the executable:
Linux tar.gz (mode 0755) or Windows ZIP. Web Dist contains `web/dist/`.
Extract both into the same directory and start `./authdock` or `authdock.exe`.

Docker users need only the matching Linux amd64/arm64 image archive
(`AuthDock-{{VERSION}}-docker-amd64.tar.gz` or
`AuthDock-{{VERSION}}-docker-arm64.tar.gz`); load it with `docker load -i`
and select the corresponding image tag `authdock:{{VERSION}}-amd64` /
`authdock:{{VERSION}}-arm64`.

Check `SHA256SUMS.txt`. See the README and deployment guide for settings,
persistent storage, backup and upgrade instructions. Update frontend and backend
together and back up existing databases before upgrading.
