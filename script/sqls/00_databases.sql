-- ============================================================
-- lucky 数据库创建
-- 执行：mysql -u root < script/sqls/00_databases.sql
-- 后续编号脚本只 USE，不重复建库。
-- ============================================================

SET NAMES utf8mb4;

CREATE DATABASE IF NOT EXISTS `gacha_identity`    DEFAULT CHARACTER SET utf8mb4; -- identity-rpc
CREATE DATABASE IF NOT EXISTS `gacha_assets`      DEFAULT CHARACTER SET utf8mb4; -- assets-rpc
CREATE DATABASE IF NOT EXISTS `gacha_draw`        DEFAULT CHARACTER SET utf8mb4; -- draw engine
CREATE DATABASE IF NOT EXISTS `gacha_base`        DEFAULT CHARACTER SET utf8mb4; -- base-rpc
CREATE DATABASE IF NOT EXISTS `gacha_marketing`   DEFAULT CHARACTER SET utf8mb4; -- marketing-rpc
CREATE DATABASE IF NOT EXISTS `gacha_play`        DEFAULT CHARACTER SET utf8mb4; -- gacha-rpc
CREATE DATABASE IF NOT EXISTS `gacha_task`        DEFAULT CHARACTER SET utf8mb4; -- task-rpc
CREATE DATABASE IF NOT EXISTS `gacha_catalog`     DEFAULT CHARACTER SET utf8mb4; -- catalog-rpc
CREATE DATABASE IF NOT EXISTS `gacha_thirdparty`  DEFAULT CHARACTER SET utf8mb4; -- integration-rpc
CREATE DATABASE IF NOT EXISTS `gacha_ops`         DEFAULT CHARACTER SET utf8mb4; -- ops-rpc
CREATE DATABASE IF NOT EXISTS `gacha_report`      DEFAULT CHARACTER SET utf8mb4; -- reporting
