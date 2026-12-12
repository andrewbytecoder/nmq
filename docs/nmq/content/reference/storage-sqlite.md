---
title: SQLite 与 rqlite
---

# SQLite 与 rqlite

`plugins/storages` 提供 SQLite/rqlite 驱动、自动迁移和 repository 支撑。数据库配置位于 `internal/config.DatabaseConfig`，路径为相对路径时以应用工作目录为基准。

该组件仍在从上游业务模型中拆分，当前不由 `cmd/nmq` 默认注册。需要启用时，应先确认依赖的接口服务和 rqlite 安装能力均已注册，并在启动前完成迁移测试。
