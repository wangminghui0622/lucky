# script/sqls

正式建库/建表 SQL，只放 schema。

执行顺序：

```text
00_databases.sql
01_identity.sql
02_assets.sql
03_draw.sql
04_base.sql
05_marketing.sql
06_gacha.sql
07_task.sql
08_catalog.sql
09_integration.sql
10_ops.sql
11_report.sql
12_play_modes.sql
```

约定：

```text
1. 不放测试数据、demo 数据、重置脚本
2. 测试 SQL 放 test/sql
3. 新表变更按编号追加或修改对应文件
4. 执行前先备份
```
