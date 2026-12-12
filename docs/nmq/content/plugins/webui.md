---
title: WebUI 组件
---

# WebUI 组件

`plugins/webui` 提供嵌入式前端、证书查看、路由信息和存储查看接口。该代码仍包含从 NCP 迁入的业务适配层，因此当前不由 NMQ 主进程默认启动。UI 新页面应只依赖稳定的 NMQ API，不直接访问 repository。
