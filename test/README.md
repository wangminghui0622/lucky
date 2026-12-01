# test

测试相关文件统一放这里。

```text
test/
  *.sh        端到端场景脚本
  sql/        仅测试环境使用的数据脚本
  tools/      Go 辅助工具
```

约定：

```text
1. script/sqls 只放 schema
2. 测试数据、重置脚本、mock 数据放 test/sql
3. 测试工具放 test/tools
4. 场景脚本按 lucky 的网关地址和接口适配
5. 不把测试 SQL 放进正式建库目录
```

常用：

```bash
bash test/run_all.sh
bash test/conc_stress.sh
```
