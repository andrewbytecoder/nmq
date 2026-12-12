---
title: 扩展 NMQ
---

# 扩展 NMQ

新能力优先实现为组件，并遵守 `interfaces/nmq` 契约。构造函数只保存选项；配置检查与依赖解析放在 `Init`；监听器和后台任务放在 `Start`；资源释放放在 `Stop`。

组件间通过两种方式协作：

- `Dependencies()` 声明生命周期依赖；
- `Services()` 发布小型接口，消费者使用 `nmq.Require[T]` 获取。

在 `cmd/nmq/nmq.go` 的 `app.Register(...)` 中注册组件。应用会检查重复组件名、重复命令、重复服务和循环依赖。
