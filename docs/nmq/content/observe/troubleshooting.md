---
title: 排障
---

# 排障

1. 查看 `log/nmq.log` 与进程退出错误。
2. 确认 `--config.file` 指向正确 YAML。
3. 查看 Prometheus 的 Go/process 指标。
4. 使用 `gops`, `gops stats <pid>` 或 `gops stack <pid>` 检查现场。
5. 对长期 CPU/内存问题启用 Pyroscope。

gops 或 Pyroscope 启动失败会作为应用准备阶段错误返回，不会静默忽略。
