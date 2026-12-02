-- 客户后台订单/短信展示数据（幂等，tenant_id=1）
SET NAMES utf8mb4;

INSERT INTO gacha_ops.admin_recharge_orders
  (id, tenant_id, order_no, user_id, amount_fen, credited_fen, discount_fen, platform, status, recharge_type,
   created_at, completed_at, refunded_at, refund_amount_fen, refund_order_no, pay_platform_order_id, pay_platform_openid, error_message)
VALUES
  (13, 1, 'RC202612010013', 1000012, 10000, 10000, 0, '支付宝', 4, '网页充值', '2026-12-01 10:10:00', '2026-12-01 10:10:03', NULL, 0, '', 'ALI202612010013', 'openid_1000012', ''),
  (12, 1, 'RC202612010012', 1000011, 5000, 5000, 0, '微信', 4, '网页充值', '2026-12-01 09:20:00', '2026-12-01 09:20:04', NULL, 0, '', 'WX202612010012', 'openid_1000011', ''),
  (11, 1, 'RC202611300011', 1000003, 20000, 20000, 100, '汇付', 4, '网页充值', '2026-11-30 18:20:00', '2026-11-30 18:20:05', NULL, 0, '', 'HF202611300011', '', ''),
  (10, 1, 'RC202611300010', 1000002, 1000, 1000, 0, '支付宝', 9, '网页充值', '2026-11-30 15:10:00', '2026-11-30 15:10:02', '2026-12-01 09:30:00', 1000, 'RF202612010001', 'ALI202611300010', 'openid_1000002', ''),
  (9, 1, 'RC202611290009', 1000012, 3000, 3000, 0, '微信', 4, '玩法充值', '2026-11-29 11:10:00', '2026-11-29 11:10:05', NULL, 0, '', 'WX202611290009', 'openid_1000012', ''),
  (8, 1, 'RC202611290008', 1000011, 1000, 1000, 0, '汇付', 1, '网页充值', '2026-11-29 10:00:00', NULL, NULL, 0, '', '', '', ''),
  (7, 1, 'RC202611280007', 1000003, 50000, 50000, 0, '支付宝', 4, '网页充值', '2026-11-28 19:10:00', '2026-11-28 19:10:06', NULL, 0, '', 'ALI202611280007', 'openid_1000003', ''),
  (6, 1, 'RC202611280006', 1000012, 10000, 10000, 0, '微信', 9, '网页充值', '2026-11-28 14:00:00', '2026-11-28 14:00:03', '2026-11-28 16:00:00', 10000, 'RF202611280002', 'WX202611280006', 'openid_1000012', ''),
  (5, 1, 'RC202611270005', 1000002, 2000, 2000, 0, '支付宝', 4, '网页充值', '2026-11-27 12:30:00', '2026-11-27 12:30:02', NULL, 0, '', 'ALI202611270005', 'openid_1000002', ''),
  (4, 1, 'RC202611270004', 1000011, 1000, 1000, 0, '微信', 4, '玩法充值', '2026-11-27 11:20:00', '2026-11-27 11:20:04', NULL, 0, '', 'WX202611270004', 'openid_1000011', ''),
  (3, 1, 'RC202611260003', 1000012, 1000, 1000, 0, '汇付', 4, '网页充值', '2026-11-26 17:40:00', '2026-11-26 17:40:03', NULL, 0, '', 'HF202611260003', '', ''),
  (2, 1, 'RC202611260002', 1000011, 1000, 1000, 0, '支付宝', 4, '网页充值', '2026-11-26 16:30:00', '2026-11-26 16:30:05', NULL, 0, '', 'ALI202611260002', 'openid_1000011', ''),
  (1, 1, 'RC202611260001', 1000002, 1000, 1000, 0, '微信', 4, '网页充值', '2026-11-26 15:20:00', '2026-11-26 15:20:02', NULL, 0, '', 'WX202611260001', 'openid_1000002', '')
ON DUPLICATE KEY UPDATE user_id=VALUES(user_id), amount_fen=VALUES(amount_fen), credited_fen=VALUES(credited_fen),
  discount_fen=VALUES(discount_fen), platform=VALUES(platform), status=VALUES(status), recharge_type=VALUES(recharge_type),
  created_at=VALUES(created_at), completed_at=VALUES(completed_at), refunded_at=VALUES(refunded_at),
  refund_amount_fen=VALUES(refund_amount_fen), refund_order_no=VALUES(refund_order_no),
  pay_platform_order_id=VALUES(pay_platform_order_id), pay_platform_openid=VALUES(pay_platform_openid), error_message=VALUES(error_message);

INSERT INTO gacha_ops.admin_refund_orders
  (id, tenant_id, order_no, user_id, real_name, alipay_account, amount_fen, status, created_at, completed_at,
   third_party_order_id, refund_merchant_id, auditor, finance_auditor, audit_remark, error_message)
VALUES
  (10, 1, 'RF202612010010', 1000012, '李晓', 'alipay_1000012', 2000, 1, '2026-12-01 11:10:00', NULL, '', '', '', '', '用户申请提现', ''),
  (9, 1, 'RF202612010009', 1000011, '王敏', 'alipay_1000011', 500, 3, '2026-12-01 10:00:00', '2026-12-01 10:20:00', 'THIRD202612010009', 'M1001', 'admin', 'finance', '审核通过', ''),
  (8, 1, 'RF202611300008', 1000003, '张伟', 'alipay_1000003', 10000, 3, '2026-11-30 19:00:00', '2026-11-30 19:30:00', 'THIRD202611300008', 'M1001', 'admin', 'finance', '审核通过', ''),
  (7, 1, 'RF202611300007', 1000002, '刘洋', 'alipay_1000002', 1000, 5, '2026-11-30 17:00:00', NULL, '', '', 'admin', '', '渠道异常', '上游退款超时'),
  (6, 1, 'RF202611290006', 1000012, '李晓', 'alipay_1000012', 300, 3, '2026-11-29 14:00:00', '2026-11-29 14:10:00', 'THIRD202611290006', 'M1001', 'admin', 'finance', '审核通过', ''),
  (5, 1, 'RF202611290005', 1000011, '王敏', 'alipay_1000011', 1000, 4, '2026-11-29 12:00:00', NULL, '', '', 'admin', '', '资料不完整', ''),
  (4, 1, 'RF202611280004', 1000002, '刘洋', 'alipay_1000002', 8800, 3, '2026-11-28 10:30:00', '2026-11-28 11:00:00', 'THIRD202611280004', 'M1001', 'admin', 'finance', '审核通过', ''),
  (3, 1, 'RF202611270003', 1000003, '张伟', 'alipay_1000003', 2000, 6, '2026-11-27 16:00:00', '2026-11-27 16:30:00', 'THIRD202611270003', 'M1001', 'admin', 'finance', '人工处理', ''),
  (2, 1, 'RF202611260002', 1000012, '李晓', 'alipay_1000012', 1000, 3, '2026-11-26 15:00:00', '2026-11-26 15:20:00', 'THIRD202611260002', 'M1001', 'admin', 'finance', '审核通过', ''),
  (1, 1, 'RF202611260001', 1000011, '王敏', 'alipay_1000011', 1000, 3, '2026-11-26 13:00:00', '2026-11-26 13:30:00', 'THIRD202611260001', 'M1001', 'admin', 'finance', '审核通过', '')
ON DUPLICATE KEY UPDATE user_id=VALUES(user_id), real_name=VALUES(real_name), alipay_account=VALUES(alipay_account),
  amount_fen=VALUES(amount_fen), status=VALUES(status), created_at=VALUES(created_at), completed_at=VALUES(completed_at),
  third_party_order_id=VALUES(third_party_order_id), refund_merchant_id=VALUES(refund_merchant_id),
  auditor=VALUES(auditor), finance_auditor=VALUES(finance_auditor), audit_remark=VALUES(audit_remark), error_message=VALUES(error_message);

INSERT INTO gacha_ops.refund_auto_config
  (id, tenant_id, remaining_amount_fen, audit_limit_fen, delay_seconds, alternate_count, alternate_amount_fen, updated_at)
VALUES (1, 1, 500000, 10000, 60, 2, 5000, NOW())
ON DUPLICATE KEY UPDATE remaining_amount_fen=VALUES(remaining_amount_fen), audit_limit_fen=VALUES(audit_limit_fen),
  delay_seconds=VALUES(delay_seconds), alternate_count=VALUES(alternate_count), alternate_amount_fen=VALUES(alternate_amount_fen);

INSERT INTO gacha_ops.admin_shipment_orders
  (id, tenant_id, order_no, user_id, status, created_at, paid_at, submitted_days, shipped_at, completed_at,
   remark, receiver_name, receiver_phone, receiver_address, logistics_company, tracking_no)
VALUES
  (8, 1, 'SH202612010008', 1000012, 3, '2026-12-01 09:10:00', '2026-12-01 09:12:00', 1, NULL, NULL, '待发货', '李晓', '13800138000', '上海市浦东新区张江路 88 号', '', ''),
  (7, 1, 'SH202611300007', 1000011, 5, '2026-11-30 14:20:00', '2026-11-30 14:22:00', 2, '2026-11-30 18:00:00', '2026-12-01 10:00:00', '', '王敏', '13900139000', '北京市朝阳区望京街 10 号', '顺丰速运', 'SF1234567890'),
  (6, 1, 'SH202611290006', 1000003, 4, '2026-11-29 11:00:00', '2026-11-29 11:05:00', 3, '2026-11-29 16:20:00', NULL, '', '张伟', '13700137000', '广州市天河区体育西路 20 号', '中通快递', 'ZT9876543210'),
  (5, 1, 'SH202611280005', 1000002, 3, '2026-11-28 15:00:00', '2026-11-28 15:03:00', 1, NULL, NULL, '', '刘洋', '13600136000', '杭州市西湖区文三路 66 号', '', ''),
  (4, 1, 'SH202611270004', 1000012, 5, '2026-11-27 10:00:00', '2026-11-27 10:02:00', 2, '2026-11-27 14:00:00', '2026-11-28 09:00:00', '', '李晓', '13800138000', '上海市浦东新区张江路 88 号', '圆通速递', 'YT1122334455'),
  (3, 1, 'SH202611260003', 1000011, 6, '2026-11-26 12:00:00', '2026-11-26 12:02:00', 0, NULL, NULL, '用户取消', '王敏', '13900139000', '北京市朝阳区望京街 10 号', '', ''),
  (2, 1, 'SH202611250002', 1000003, 5, '2026-11-25 09:30:00', '2026-11-25 09:32:00', 4, '2026-11-25 18:00:00', '2026-11-26 11:00:00', '', '张伟', '13700137000', '广州市天河区体育西路 20 号', '顺丰速运', 'SF5566778899'),
  (1, 1, 'SH202611240001', 1000002, 5, '2026-11-24 08:00:00', '2026-11-24 08:02:00', 2, '2026-11-24 12:00:00', '2026-11-25 09:00:00', '', '刘洋', '13600136000', '杭州市西湖区文三路 66 号', '京东物流', 'JD6677889900')
ON DUPLICATE KEY UPDATE user_id=VALUES(user_id), status=VALUES(status), created_at=VALUES(created_at),
  paid_at=VALUES(paid_at), submitted_days=VALUES(submitted_days), shipped_at=VALUES(shipped_at),
  completed_at=VALUES(completed_at), remark=VALUES(remark), receiver_name=VALUES(receiver_name),
  receiver_phone=VALUES(receiver_phone), receiver_address=VALUES(receiver_address),
  logistics_company=VALUES(logistics_company), tracking_no=VALUES(tracking_no);

INSERT INTO gacha_ops.admin_shipment_items
  (id, tenant_id, order_id, warehouse_item_id, box_id, item_name, image_url, quantity, created_at)
VALUES
  (1, 1, 8, 1001, 1000001, '夏日限定手办', '', 1, '2026-12-01 09:10:00'),
  (2, 1, 8, 1002, 1000001, '联名徽章套装', '', 2, '2026-12-01 09:10:00'),
  (3, 1, 7, 1003, 2000001, '收藏卡牌', '', 1, '2026-11-30 14:20:00'),
  (4, 1, 6, 1004, 3000001, '限定毛绒公仔', '', 1, '2026-11-29 11:00:00'),
  (5, 1, 5, 1005, 1000001, '亚克力立牌', '', 3, '2026-11-28 15:00:00'),
  (6, 1, 4, 1006, 2000001, '集换式卡包', '', 2, '2026-11-27 10:00:00'),
  (7, 1, 2, 1007, 1000001, '联名钥匙扣', '', 1, '2026-11-25 09:30:00'),
  (8, 1, 1, 1008, 3000001, '限定手办', '', 1, '2026-11-24 08:00:00')
ON DUPLICATE KEY UPDATE item_name=VALUES(item_name), quantity=VALUES(quantity), box_id=VALUES(box_id);

INSERT INTO gacha_ops.admin_sms_records
  (id, tenant_id, user_id, phone, scene, content, status, sent_at, created_at, error_message)
VALUES
  (12, 1, 1000012, '13800138000', 'LOGIN', '验证码 123456，5 分钟内有效。', 'SUCCESS', '2026-12-01 10:00:00', '2026-12-01 10:00:00', ''),
  (11, 1, 1000011, '13900139000', 'BIND_PHONE', '您正在绑定手机号，验证码 654321。', 'SUCCESS', '2026-12-01 09:30:00', '2026-12-01 09:30:00', ''),
  (10, 1, 1000003, '13700137000', 'REFUND', '您的退款申请已提交，请留意到账通知。', 'SUCCESS', '2026-11-30 18:00:00', '2026-11-30 18:00:00', ''),
  (9, 1, 1000002, '13600136000', 'LOGIN', '验证码 888888，5 分钟内有效。', 'FAILED', NULL, '2026-11-30 15:00:00', '运营商网关超时'),
  (8, 1, 1000012, '13800138000', 'SHIPMENT', '您的发货订单已发出，物流单号 SF1234567890。', 'SUCCESS', '2026-11-30 14:00:00', '2026-11-30 14:00:00', ''),
  (7, 1, 1000011, '13900139000', 'CAMPAIGN', '活动奖励已到账，请前往任务中心查看。', 'SUCCESS', '2026-11-29 12:00:00', '2026-11-29 12:00:00', ''),
  (6, 1, 1000003, '13700137000', 'LOGIN', '验证码 111111，5 分钟内有效。', 'SUCCESS', '2026-11-29 10:00:00', '2026-11-29 10:00:00', ''),
  (5, 1, 1000012, '13800138000', 'REFUND', '您的退款已到账。', 'SUCCESS', '2026-11-28 16:10:00', '2026-11-28 16:10:00', ''),
  (4, 1, 1000002, '13600136000', 'BIND_PHONE', '验证码 222222。', 'SUCCESS', '2026-11-28 11:00:00', '2026-11-28 11:00:00', ''),
  (3, 1, 1000011, '13900139000', 'SHIPMENT', '您的订单已签收。', 'SUCCESS', '2026-11-27 18:00:00', '2026-11-27 18:00:00', ''),
  (2, 1, 1000003, '13700137000', 'CAMPAIGN', '签到奖励已发放。', 'SUCCESS', '2026-11-26 09:00:00', '2026-11-26 09:00:00', ''),
  (1, 1, 1000012, '13800138000', 'LOGIN', '验证码 333333。', 'SUCCESS', '2026-11-25 08:00:00', '2026-11-25 08:00:00', '')
ON DUPLICATE KEY UPDATE phone=VALUES(phone), scene=VALUES(scene), content=VALUES(content), status=VALUES(status),
  sent_at=VALUES(sent_at), created_at=VALUES(created_at), error_message=VALUES(error_message);
