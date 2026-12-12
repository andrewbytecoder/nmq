---
title: 配置概览
---

# 配置概览

默认配置文件是 `manifest/config/nmq.yaml`，可通过 `--config.file` 指定其他 YAML。相对路径以 `--work.dir` 为基准解析。

配置分三层：

- `internal/config`：进程启动配置与通用配置；
- `internal/config/dynamic`：代理路由、服务和中间件；
- `internal/config/runtimecfg`：启动后生成的 HTTP/TCP/UDP 运行时状态。

环境变量中的点和短横线会映射为下划线，便于容器与 Kubernetes 注入。
