-- 支付单增加业务扩展信息，供对碰等玩法在支付成功后恢复报价/券/积分/外观上下文。
ALTER TABLE gacha_assets.payment_orders
  ADD COLUMN metadata_json text NOT NULL COMMENT '业务扩展信息 JSON（如对碰报价/券/积分/外观）' AFTER pay_url;
