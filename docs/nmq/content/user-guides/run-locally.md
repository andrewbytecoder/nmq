---
title: 本地运行
---

# 本地运行

```bash
go mod download
go build -o nmq ./cmd/nmq
./nmq --config.file manifest/config/nmq.yaml
```

PowerShell：

```powershell
go build -o nmq.exe ./cmd/nmq
.\nmq.exe --config.file manifest\config\nmq.yaml
```

本地诊断可直接运行 `gops`；如需持续剖析，再设置 `NMQ_PYROSCOPE_ENABLE` 与服务地址。
