---
title: 运行时目录
---

# 运行时目录

```text
nmq/
├── cmd/nmq/                 # 进程入口
├── interfaces/nmq/          # 组件契约
├── internal/application/    # 生命周期宿主
├── internal/config/         # 配置模型
├── internal/metrics/        # 指标框架
├── pkg/                     # 公共工具
├── plugins/                 # NMQ 组件
├── manifest/config/         # 示例配置
└── version/                 # 构建与组件版本
```

运行时通常需要配置、证书和日志目录。路径统一通过应用 Context 传给组件。
