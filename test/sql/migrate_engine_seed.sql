-- 保存客户端 engine_seed，供 gacha/infinite 开奖使用。
ALTER TABLE gacha_trade.orders
  ADD COLUMN `engine_seed` varchar(64) NOT NULL DEFAULT '' COMMENT '抽奖引擎种子（64 位十六进制）' AFTER `payment_id`;

ALTER TABLE gacha_play.gashapon_orders
  ADD COLUMN `engine_seed` varchar(64) NOT NULL DEFAULT '' COMMENT '抽奖引擎种子（64 位十六进制）' AFTER `payment_id`;

ALTER TABLE gacha_play.infinite_orders
  ADD COLUMN `engine_seed` varchar(64) NOT NULL DEFAULT '' COMMENT '抽奖引擎种子（64 位十六进制）' AFTER `payment_id`;
