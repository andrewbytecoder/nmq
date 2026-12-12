---
title: 可观测性
---

# 可观测性

NMQ 的诊断能力由应用框架统一启动：

- Zap 滚动日志；
- Prometheus registry 与 Go/process 指标；
- gops 进程诊断；
- Pyroscope 持续性能剖析。

gops 可通过 `NMQ_GOPS_ENABLE=true` 启用；Windows 开发环境默认启用。Pyroscope 使用：

```bash
NMQ_PYROSCOPE_ENABLE=true
NMQ_PYROSCOPE_SERVER_ADDRESS=http://pyroscope:4040
```

旧的 `DP_GOPROF_ENABLE`、`DP_PYROSCOPE_ENABLE` 和 `DP_PYROSCOPE_SERVER_ADDRESS` 暂时保留兼容。
