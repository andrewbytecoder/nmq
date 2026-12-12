---
title: CLI
---

# CLI

```bash
nmq --help
nmq --config.file manifest/config/nmq.yaml
nmq proxy --help
```

全局参数属于应用运行时；组件命令由 `CommandProvider` 提供。重复命令名或重复服务名会在注册/初始化阶段直接报错。
