# test/tools

测试辅助工具（Go）。

```text
mock 支付
发券/资格/任务 CLI
手机号/第三方登录调试
```

工具依赖 `apps/` 生成后的 RPC client；服务骨架生成后再迁入，避免根模块编译失败。
