-- ============================================================
-- gacha_ops - 发货单售后/关闭信息
-- 用于对齐后台发货单的关闭来源、关闭原因、资产归还状态。
-- ============================================================

SET NAMES utf8mb4;

USE `gacha_ops`;

ALTER TABLE `admin_shipment_orders`
  ADD COLUMN `reservation_id` bigint NOT NULL DEFAULT '0' COMMENT '预留ID' AFTER `user_id`,
  ADD COLUMN `closed_at` datetime DEFAULT NULL COMMENT '关闭时间' AFTER `completed_at`,
  ADD COLUMN `closed_by` varchar(16) NOT NULL DEFAULT '' COMMENT '关闭来源：user/admin' AFTER `closed_at`,
  ADD COLUMN `close_reason` varchar(255) NOT NULL DEFAULT '' COMMENT '关闭原因' AFTER `closed_by`,
  ADD COLUMN `assets_released` tinyint(1) NOT NULL DEFAULT '0' COMMENT '资产是否已归还集品' AFTER `close_reason`;
