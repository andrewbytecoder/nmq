---
title: Proxy 组件
---

# Proxy 组件

`plugins/proxy` 包含 HTTP/TCP/UDP 路由、TLS、健康检查、请求装饰器和多种负载均衡策略。组件提供 `proxy` 子命令并由主进程默认注册。

路由模型位于 `internal/config/dynamic`，启动后的只读状态位于 `internal/config/runtimecfg`。
