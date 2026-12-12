---
title: 功能矩阵
---

# 功能矩阵

| 分类 | 能力 |
| --- | --- |
| 应用框架 | 组件注册、依赖拓扑排序、Init/Start/Stop、优雅退出 |
| CLI | Cobra 根命令与组件子命令 |
| 配置 | YAML、环境变量、动态路由与运行时配置模型 |
| 可观测性 | Zap 日志、Prometheus、gops、Pyroscope |
| 网络 | HTTP client、代理、TLS、健康检查、负载均衡 |
| 消息 | MQ producer/consumer 组件骨架 |
| 运维工具 | Helm v2/v3/v4、Kubernetes、etcd、JWT、远程执行、版本清单 |

NCP 中的 dpcore/dpproxy 业务不是 NMQ 的默认运行组件；这里只迁移它们依赖的通用框架与工具。
