-- ============================================================
-- gacha_play - 对对碰外观预设
-- 用户自定义 9 图画板预设与用户当前使用的外观选择。
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_play`;

CREATE TABLE IF NOT EXISTS `match_face_presets` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '预设ID',
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '所属用户ID',
  `name` varchar(128) NOT NULL DEFAULT '' COMMENT '预设名称',
  `image_urls_json` text NOT NULL COMMENT '9张图案URL JSON数组',
  `cover_image_url` varchar(512) NOT NULL DEFAULT '' COMMENT '封面图',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_tenant_user` (`tenant_id`,`user_id`,`id`)
) ENGINE=InnoDB AUTO_INCREMENT=100000001 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰用户自定义面预设';

CREATE TABLE IF NOT EXISTS `match_user_preset_selections` (
  `tenant_id` bigint NOT NULL COMMENT '租户ID',
  `user_id` bigint NOT NULL COMMENT '用户ID',
  `face_preset_id` bigint NOT NULL DEFAULT '0' COMMENT '当前面预设ID（0或1表示系统默认）',
  `back_preset_id` bigint NOT NULL DEFAULT '0' COMMENT '当前背预设ID',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`tenant_id`,`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对对碰用户外观预设选择';
ALTER TABLE `match_face_presets` AUTO_INCREMENT = 100000001;
