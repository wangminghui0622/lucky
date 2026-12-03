-- 开发库清理：engine_seed 改为必填，不再允许空字符串。
ALTER TABLE gacha_trade.orders
  MODIFY `engine_seed` varchar(64) NOT NULL COMMENT '抽奖引擎种子（64 位十六进制）';

ALTER TABLE gacha_play.gashapon_orders
  MODIFY `engine_seed` varchar(64) NOT NULL COMMENT '抽奖引擎种子（64 位十六进制）';

ALTER TABLE gacha_play.infinite_orders
  MODIFY `engine_seed` varchar(64) NOT NULL COMMENT '抽奖引擎种子（64 位十六进制）';
