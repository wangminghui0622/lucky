-- 并发压测前调整 MySQL 连接上限并持久化（MySQL 8 SET PERSIST，重启后仍生效）。
-- 100 并发实测需要 >= 500；建议压 500/1000 前设为 1000。
SET PERSIST max_connections = 1000;
