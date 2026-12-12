---
title: Metrics
---

# Metrics

`internal/metrics` 封装 Prometheus registry，并可按配置注册 Go runtime 与进程指标。应用启动时把 registry 作为 `nmq-metrics-registry` 服务发布，组件通过 `Context.Resolve` 或 `nmq.Require` 获取，避免依赖具体实现。

业务指标应在组件初始化阶段注册，重复名称会被拒绝；测试可使用独立 registry 避免全局状态污染。
