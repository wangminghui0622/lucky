-- 图鉴集合（管理端）
SET NAMES utf8mb4;
USE `gacha_play`;

CREATE TABLE IF NOT EXISTS `collection_sets` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '自增主键',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `code` varchar(64) NOT NULL COMMENT '集合编码',
  `name` varchar(128) NOT NULL COMMENT '集合名称',
  `version` bigint NOT NULL DEFAULT '1' COMMENT '版本号',
  `status` bigint NOT NULL DEFAULT '1' COMMENT '状态：1=进行中 2=已结束 3=已下线',
  `accumulate_type` bigint NOT NULL DEFAULT '1' COMMENT '累计方式：1=永久累计 2=限时累计',
  `cycle_type` bigint NOT NULL DEFAULT '0' COMMENT '循环领取：0=单轮，N=轮数，-1=无限轮',
  `sort` bigint NOT NULL DEFAULT '0' COMMENT '排序',
  `config_json` json DEFAULT NULL COMMENT '图鉴配置 JSON',
  `start_at` varchar(32) NOT NULL DEFAULT '' COMMENT '限时开始',
  `end_at` varchar(32) NOT NULL DEFAULT '' COMMENT '限时结束',
  `created_at` datetime(3) DEFAULT NULL COMMENT '创建时间',
  `updated_at` datetime(3) DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_tenant_code` (`tenant_id`,`code`),
  KEY `idx_tenant_status_sort` (`tenant_id`,`status`,`sort`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='图鉴集合表';
