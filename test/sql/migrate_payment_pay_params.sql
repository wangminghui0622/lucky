-- 支付单增加渠道支付参数（微信小程序 wx.requestPayment 等）。
ALTER TABLE gacha_assets.payment_orders
  ADD COLUMN pay_params_json text NOT NULL COMMENT '渠道支付参数 JSON（微信小程序 wx.requestPayment 等）' AFTER metadata_json;
