---
title: 注册组件
---

# 注册组件

```go
type Component struct { nmq.Base }

func (c *Component) Name() string { return "example" }
func (c *Component) Dependencies() []string { return nil }
func (c *Component) Init(ctx nmq.Context) error { c.Bind(ctx); return nil }
func (c *Component) Start(context.Context) error { return nil }
func (c *Component) Stop(context.Context) error { return nil }
```

在入口集中注册：

```go
if err := app.Register(example.New()); err != nil {
    return nil, err
}
```

不要让组件构造函数注册其他组件，也不要依赖具体的 `application.Application` 类型。
