---
title: Storages 组件
---

# Storages 组件

`plugins/storages` 是从 NCP 迁入的 SQLite/rqlite 支撑代码。公共驱动、迁移和 repository 能力已保留；由于上层业务接口仍在拆分，它目前不由 `cmd/nmq` 默认注册。新增 NMQ 业务存储时应优先定义小型接口，再由组件发布服务。
