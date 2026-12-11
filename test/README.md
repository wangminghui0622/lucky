# test

测试相关文件统一放这里。

```text
test/
  sql/        仅测试环境使用的数据脚本
  tools/      Go 辅助工具
  backup/     本地数据库备份（不提交）
```

约定：

```text
1. script/sqls 只放 schema
2. 测试数据、重置脚本、mock 数据放 test/sql
3. 测试工具放 test/tools
4. 场景脚本按 lucky 的网关地址和接口编写
5. 不把测试 SQL 放进正式建库目录
```

M1 测试池：

```powershell
$env:LUCKY_DB_DSN = "root:***@tcp(192.168.197.128:3306)/?charset=utf8mb4&parseTime=true&multiStatements=true"
go run ./test/tools/sqlcli -f test/sql/seed_m1_pool.sql
```

SQL 工具：

```powershell
# 列表
go run ./test/tools/sqlcli -list

# 看表
go run ./test/tools/sqlcli -tables gacha_play

# 执行查询
go run ./test/tools/sqlcli -q "SELECT * FROM gacha_play.gashapon_pools"
```

连接串从 `LUCKY_DB_DSN` 读取，也可用 `-dsn` 覆盖。

后续新增：

```text
test/load/concurrency.mjs    HTTP 并发/超卖压测
script/test/concurrency.sh   Go 并发/幂等/死锁回归
test/scenario_*.sh           按新网关 /gacha/api/v1 编写的场景脚本
```
