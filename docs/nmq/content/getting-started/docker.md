---
title: Docker 快速开始
---

# Docker 快速开始

```bash
docker build -t nmq:local .
docker run --rm -p 8080:8080 \
  -v "$PWD/manifest/config:/config:ro" \
  nmq:local /home/nmquser/nmq --config.file /config/nmq.yaml
```

生产环境应挂载独立的配置、证书和日志目录，并按需设置 NMQ 的诊断环境变量。
