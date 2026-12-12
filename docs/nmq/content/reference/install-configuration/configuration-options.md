---
title: 配置选项
---

# 配置选项

应用公共参数包括 `--config.file`、`--work.dir`、`--remote.work.dir` 与 `--cert.path`。组件可通过 `CommandProvider` 增加自己的子命令和参数，但不得修改其他组件命令。

NMQ 同时保留代理动态配置以及从 NCP 迁入的存储/部署基础类型；主配置只应声明当前启用组件实际使用的字段。
