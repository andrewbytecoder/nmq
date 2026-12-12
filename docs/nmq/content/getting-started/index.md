---
title: 快速开始
---

# 快速开始

要求 Go 1.25.1 或更高版本。

```bash
go mod download
go test ./...
go run ./cmd/nmq --config.file manifest/config/nmq.yaml
```

查看命令：

```bash
go run ./cmd/nmq --help
go run ./cmd/nmq proxy --help
```

主进程收到 `SIGINT` 或 `SIGTERM` 后，会按组件启动顺序的逆序执行停止逻辑。
