---
title: 组件接口
---

# 组件接口

组件必须实现：

```go
type Component interface {
    Name() string
    Dependencies() []string
    Init(Context) error
    Start(context.Context) error
    Stop(context.Context) error
}
```

可选接口包括 `Versioned`、`ServiceProvider` 与 `CommandProvider`。依赖列表填写组件名，服务通过 `Services()` 发布并用 `nmq.Require[T]` 解析。构造函数应无副作用，资源分配放在 `Init` 或 `Start`。
