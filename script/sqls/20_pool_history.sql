-- 赏池操作历史（审计）
SET NAMES utf8mb4;
USE `gacha_play`;

CREATE TABLE IF NOT EXISTS `pool_operation_logs` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `pool_id` bigint NOT NULL COMMENT '赏池ID',
  `mode` varchar(32) NOT NULL COMMENT '玩法：gashapon/infinite/memorymatch',
  `action` varchar(32) NOT NULL COMMENT 'CREATE/UPDATE/PUBLISH/OFFLINE/VOID/STATUS',
  `before_json` json DEFAULT NULL COMMENT '操作前快照',
  `after_json` json DEFAULT NULL COMMENT '操作后快照',
  `reason` varchar(255) NOT NULL DEFAULT '' COMMENT '操作原因',
  `operator_id` bigint NOT NULL DEFAULT '0' COMMENT '操作人',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '操作时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_pool_created` (`tenant_id`,`pool_id`,`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='赏池操作历史';

DROP TRIGGER IF EXISTS `trg_gashapon_pools_ai`;
CREATE TRIGGER `trg_gashapon_pools_ai` AFTER INSERT ON `gashapon_pools` FOR EACH ROW
INSERT INTO `pool_operation_logs`
  (`tenant_id`,`pool_id`,`mode`,`action`,`before_json`,`after_json`,`created_at`)
VALUES
  (NEW.tenant_id, NEW.id, 'gashapon', 'CREATE', NULL,
   JSON_OBJECT('id', NEW.id, 'name', NEW.name, 'status', NEW.status, 'total_tickets', NEW.total_tickets,
     'price_fen', NEW.price_fen, 'bucket_count', NEW.bucket_count, 'config_json', NEW.config_json,
     'version', NEW.version, 'published_at', NEW.published_at, 'created_at', NEW.created_at, 'updated_at', NEW.updated_at),
   NOW(3));

DROP TRIGGER IF EXISTS `trg_gashapon_pools_au`;
CREATE TRIGGER `trg_gashapon_pools_au` AFTER UPDATE ON `gashapon_pools` FOR EACH ROW
INSERT INTO `pool_operation_logs`
  (`tenant_id`,`pool_id`,`mode`,`action`,`before_json`,`after_json`,`created_at`)
VALUES
  (NEW.tenant_id, NEW.id, 'gashapon',
   CASE
     WHEN OLD.status <> NEW.status AND NEW.status = 1 THEN 'PUBLISH'
     WHEN OLD.status <> NEW.status AND NEW.status = 3 THEN 'OFFLINE'
     WHEN OLD.status <> NEW.status AND NEW.status = 4 THEN 'VOID'
     WHEN OLD.status <> NEW.status THEN 'STATUS'
     ELSE 'UPDATE'
   END,
   JSON_OBJECT('id', OLD.id, 'name', OLD.name, 'status', OLD.status, 'total_tickets', OLD.total_tickets,
     'price_fen', OLD.price_fen, 'bucket_count', OLD.bucket_count, 'config_json', OLD.config_json,
     'version', OLD.version, 'published_at', OLD.published_at, 'created_at', OLD.created_at, 'updated_at', OLD.updated_at),
   JSON_OBJECT('id', NEW.id, 'name', NEW.name, 'status', NEW.status, 'total_tickets', NEW.total_tickets,
     'price_fen', NEW.price_fen, 'bucket_count', NEW.bucket_count, 'config_json', NEW.config_json,
     'version', NEW.version, 'published_at', NEW.published_at, 'created_at', NEW.created_at, 'updated_at', NEW.updated_at),
   NOW(3));

DROP TRIGGER IF EXISTS `trg_infinite_pools_ai`;
CREATE TRIGGER `trg_infinite_pools_ai` AFTER INSERT ON `infinite_pools` FOR EACH ROW
INSERT INTO `pool_operation_logs`
  (`tenant_id`,`pool_id`,`mode`,`action`,`before_json`,`after_json`,`created_at`)
VALUES
  (NEW.tenant_id, NEW.id, 'infinite', 'CREATE', NULL,
   JSON_OBJECT('id', NEW.id, 'name', NEW.name, 'status', NEW.status, 'price_fen', NEW.price_fen,
     'config_json', NEW.config_json, 'version', NEW.version, 'published_at', NEW.published_at,
     'created_at', NEW.created_at, 'updated_at', NEW.updated_at),
   NOW(3));

DROP TRIGGER IF EXISTS `trg_infinite_pools_au`;
CREATE TRIGGER `trg_infinite_pools_au` AFTER UPDATE ON `infinite_pools` FOR EACH ROW
INSERT INTO `pool_operation_logs`
  (`tenant_id`,`pool_id`,`mode`,`action`,`before_json`,`after_json`,`created_at`)
VALUES
  (NEW.tenant_id, NEW.id, 'infinite',
   CASE
     WHEN OLD.status <> NEW.status AND NEW.status = 1 THEN 'PUBLISH'
     WHEN OLD.status <> NEW.status AND NEW.status = 2 THEN 'OFFLINE'
     WHEN OLD.status <> NEW.status AND NEW.status = 3 THEN 'VOID'
     WHEN OLD.status <> NEW.status THEN 'STATUS'
     ELSE 'UPDATE'
   END,
   JSON_OBJECT('id', OLD.id, 'name', OLD.name, 'status', OLD.status, 'price_fen', OLD.price_fen,
     'config_json', OLD.config_json, 'version', OLD.version, 'published_at', OLD.published_at,
     'created_at', OLD.created_at, 'updated_at', OLD.updated_at),
   JSON_OBJECT('id', NEW.id, 'name', NEW.name, 'status', NEW.status, 'price_fen', NEW.price_fen,
     'config_json', NEW.config_json, 'version', NEW.version, 'published_at', NEW.published_at,
     'created_at', NEW.created_at, 'updated_at', NEW.updated_at),
   NOW(3));

DROP TRIGGER IF EXISTS `trg_match_pools_ai`;
CREATE TRIGGER `trg_match_pools_ai` AFTER INSERT ON `match_pools` FOR EACH ROW
INSERT INTO `pool_operation_logs`
  (`tenant_id`,`pool_id`,`mode`,`action`,`before_json`,`after_json`,`created_at`)
VALUES
  (NEW.tenant_id, NEW.id, 'memorymatch', 'CREATE', NULL,
   JSON_OBJECT('id', NEW.id, 'name', NEW.name, 'status', NEW.status, 'price_fen', NEW.price_fen,
     'rounds_per_purchase', NEW.rounds_per_purchase, 'max_pair_count', NEW.max_pair_count,
     'config_json', NEW.config_json, 'version', NEW.version, 'published_at', NEW.published_at,
     'created_at', NEW.created_at, 'updated_at', NEW.updated_at),
   NOW(3));

DROP TRIGGER IF EXISTS `trg_match_pools_au`;
CREATE TRIGGER `trg_match_pools_au` AFTER UPDATE ON `match_pools` FOR EACH ROW
INSERT INTO `pool_operation_logs`
  (`tenant_id`,`pool_id`,`mode`,`action`,`before_json`,`after_json`,`created_at`)
VALUES
  (NEW.tenant_id, NEW.id, 'memorymatch',
   CASE
     WHEN OLD.status <> NEW.status AND NEW.status = 1 THEN 'PUBLISH'
     WHEN OLD.status <> NEW.status AND NEW.status = 2 THEN 'OFFLINE'
     WHEN OLD.status <> NEW.status AND NEW.status = 3 THEN 'VOID'
     WHEN OLD.status <> NEW.status THEN 'STATUS'
     ELSE 'UPDATE'
   END,
   JSON_OBJECT('id', OLD.id, 'name', OLD.name, 'status', OLD.status, 'price_fen', OLD.price_fen,
     'rounds_per_purchase', OLD.rounds_per_purchase, 'max_pair_count', OLD.max_pair_count,
     'config_json', OLD.config_json, 'version', OLD.version, 'published_at', OLD.published_at,
     'created_at', OLD.created_at, 'updated_at', OLD.updated_at),
   JSON_OBJECT('id', NEW.id, 'name', NEW.name, 'status', NEW.status, 'price_fen', NEW.price_fen,
     'rounds_per_purchase', NEW.rounds_per_purchase, 'max_pair_count', NEW.max_pair_count,
     'config_json', NEW.config_json, 'version', NEW.version, 'published_at', NEW.published_at,
     'created_at', NEW.created_at, 'updated_at', NEW.updated_at),
   NOW(3));

-- 为已存在的赏池补一条创建记录（幂等）
INSERT INTO `pool_operation_logs` (`tenant_id`,`pool_id`,`mode`,`action`,`before_json`,`after_json`,`created_at`)
SELECT p.tenant_id, p.id, 'gashapon', 'CREATE', NULL,
  JSON_OBJECT('id', p.id, 'name', p.name, 'status', p.status, 'total_tickets', p.total_tickets,
    'price_fen', p.price_fen, 'bucket_count', p.bucket_count, 'config_json', p.config_json,
    'version', p.version, 'published_at', p.published_at, 'created_at', p.created_at, 'updated_at', p.updated_at),
  p.created_at
FROM `gashapon_pools` p
WHERE NOT EXISTS (
  SELECT 1 FROM `pool_operation_logs` l
  WHERE l.tenant_id=p.tenant_id AND l.pool_id=p.id AND l.mode='gashapon' AND l.action='CREATE'
);

INSERT INTO `pool_operation_logs` (`tenant_id`,`pool_id`,`mode`,`action`,`before_json`,`after_json`,`created_at`)
SELECT p.tenant_id, p.id, 'infinite', 'CREATE', NULL,
  JSON_OBJECT('id', p.id, 'name', p.name, 'status', p.status, 'price_fen', p.price_fen,
    'config_json', p.config_json, 'version', p.version, 'published_at', p.published_at,
    'created_at', p.created_at, 'updated_at', p.updated_at),
  p.created_at
FROM `infinite_pools` p
WHERE NOT EXISTS (
  SELECT 1 FROM `pool_operation_logs` l
  WHERE l.tenant_id=p.tenant_id AND l.pool_id=p.id AND l.mode='infinite' AND l.action='CREATE'
);

INSERT INTO `pool_operation_logs` (`tenant_id`,`pool_id`,`mode`,`action`,`before_json`,`after_json`,`created_at`)
SELECT p.tenant_id, p.id, 'memorymatch', 'CREATE', NULL,
  JSON_OBJECT('id', p.id, 'name', p.name, 'status', p.status, 'price_fen', p.price_fen,
    'rounds_per_purchase', p.rounds_per_purchase, 'max_pair_count', p.max_pair_count,
    'config_json', p.config_json, 'version', p.version, 'published_at', p.published_at,
    'created_at', p.created_at, 'updated_at', p.updated_at),
  p.created_at
FROM `match_pools` p
WHERE NOT EXISTS (
  SELECT 1 FROM `pool_operation_logs` l
  WHERE l.tenant_id=p.tenant_id AND l.pool_id=p.id AND l.mode='memorymatch' AND l.action='CREATE'
);
