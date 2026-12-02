-- 下载中心导出任务表
SET NAMES utf8mb4;
USE `gacha_ops`;

CREATE TABLE IF NOT EXISTS `export_task` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '任务ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `task_type` varchar(64) NOT NULL COMMENT '任务类型',
  `task_name` varchar(128) NOT NULL COMMENT '任务名称',
  `status` tinyint unsigned NOT NULL DEFAULT '1' COMMENT '1 PENDING 2 RUNNING 3 SUCCESS 4 FAILED 5 EXPIRED',
  `progress` int unsigned NOT NULL DEFAULT '0' COMMENT '进度 0-100',
  `filename` varchar(255) NOT NULL DEFAULT '' COMMENT '文件名',
  `params` varchar(512) NOT NULL DEFAULT '' COMMENT '任务参数',
  `file_size` bigint NOT NULL DEFAULT '0' COMMENT '文件大小（字节）',
  `failure_reason` varchar(512) NOT NULL DEFAULT '' COMMENT '失败原因',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_status` (`tenant_id`,`status`,`id`),
  KEY `idx_tenant_type` (`tenant_id`,`task_type`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='下载中心导出任务';
