---
title: MQ 组件
---

# MQ 组件

`plugins/mq` 提供消息队列组件骨架及 producer/consumer 包。组件名为 `mq`，由主进程默认注册。具体 broker、连接、重试和消息格式应通过该组件自己的配置与服务接口扩展，不应写入应用框架。
