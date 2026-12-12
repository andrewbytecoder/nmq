---
title: NMQ 应用运行时
---

# NMQ 应用运行时

`internal/application` 是组件宿主而不是业务插件。它负责：

- 创建 `nmq` 根命令和全局参数；
- 注册组件并检查名称、命令和服务冲突；
- 根据 `Dependencies()` 生成启动顺序并检测环；
- 调用 `Init`、发布服务、执行 `Start`；
- 退出时逆序执行 `Stop`；
- 初始化配置、指标、协程池、gops 和 Pyroscope。

组件只依赖 `interfaces/nmq`，不应导入 `internal/application`。
