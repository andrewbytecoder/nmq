---
title: 日志
---

# 日志

`cmd/nmq` 使用 `pkg/utils` 创建 Zap 滚动日志器，默认写入 `log/nmq.log` 并同步输出到控制台。组件通过 `nmq.Context.GetLogger()` 共享进程 logger。

建议业务日志始终附带组件名、请求标识和远端地址；访问日志由代理中间件产生，不应在 handler 中重复记录请求体或敏感凭据。
