---
title: NMQ
description: NMQ 框架、消息队列与代理能力总览。
---

# NMQ

NMQ（Not only a message queue）是一个 Go 组件化运行时。它沿用 NCP 已验证的应用框架：统一的组件生命周期、依赖排序、服务发布、Cobra 命令、配置加载、指标、日志、gops 与 Pyroscope；业务能力则由 NMQ 自己的插件提供。

当前主进程位于 `cmd/nmq`，默认注册：

- `mq`：消息队列组件；
- `proxy`：HTTP/TCP/UDP 代理基础能力。

仓库还包含正在适配的 `storages` 与 `webui`。它们保留在代码树中，但不会在依赖完整前由主进程强制启动。

## 运行时结构

1. `internal/application` 创建根命令并管理组件生命周期。
2. `interfaces/nmq` 定义组件、上下文、服务和命令契约。
3. `internal/config` 负责静态、动态和运行时配置。
4. `internal/metrics` 提供 Prometheus registry。
5. `pkg` 保存从 NCP 对齐的可复用工具库。
6. `plugins` 实现 NMQ 业务能力。

从 [快速开始](getting-started/index.md) 开始，或直接查看 [组件接口](reference/routing-configuration/component-interfaces.md)。
