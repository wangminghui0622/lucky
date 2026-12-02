SET NAMES utf8mb4;
USE gacha_ops;

SET @task_plan_blob = '{"tasks":[{"taskId":101,"version":1,"name":"每日抽赏 5 次","period":2,"metric":1,"target":5,"cycleLimit":1,"rewardTemplateId":"CONSOLE-1","rewardCount":1},{"taskId":102,"version":1,"name":"每周累计抽赏 100 元","period":3,"metric":2,"target":10000,"cycleLimit":1,"rewardTemplateId":"CONSOLE-2","rewardCount":1},{"taskId":103,"version":1,"name":"累计充值 500 元","period":1,"metric":4,"target":50000,"cycleLimit":1,"rewardTemplateId":"CONSOLE-3","rewardCount":1},{"taskId":104,"version":1,"name":"每日签到","period":2,"metric":5,"target":1,"cycleLimit":1,"rewardTemplateId":"CONSOLE-1","rewardCount":1}],"passes":[{"passId":201,"version":1,"name":"夏日通行证","xpPerLevel":100,"maxLevel":10,"rewards":[{"level":1,"track":1,"rewardTemplateId":"CONSOLE-1","rewardCount":1},{"level":1,"track":2,"rewardTemplateId":"CONSOLE-2","rewardCount":1},{"level":2,"track":1,"rewardTemplateId":"CONSOLE-2","rewardCount":1},{"level":2,"track":2,"rewardTemplateId":"CONSOLE-3","rewardCount":1}],"xpPerSpendMinor":1,"premiumLine":2,"premiumMemberLevel":2}],"memberTiers":[{"level":1,"spendMinor":10000,"rewardTemplateId":"CONSOLE-1","rewardCount":1},{"level":2,"spendMinor":50000,"rewardTemplateId":"CONSOLE-2","rewardCount":1},{"level":3,"spendMinor":200000,"rewardTemplateId":"CONSOLE-3","rewardCount":2}]}';

INSERT INTO task_plan_head (singleton_id, current_version, latest_version, updated_at, tenant_id)
VALUES (1, 1, 1, NOW(3), 1)
ON DUPLICATE KEY UPDATE current_version=GREATEST(current_version, 1), latest_version=GREATEST(latest_version, 1), updated_at=NOW(3);

INSERT INTO task_plan_version
  (version, status, config_hash, config_blob, created_at, published_at, tenant_id)
VALUES (1, 2, UNHEX(SHA2(@task_plan_blob, 256)), @task_plan_blob, NOW(3), NOW(3), 1)
ON DUPLICATE KEY UPDATE config_hash=VALUES(config_hash), config_blob=VALUES(config_blob), status=2, published_at=VALUES(published_at);

INSERT INTO gacha_task.task_progress (user_id, task_id, period_key, amount, claimed_count, updated_at, tenant_id)
VALUES
  (1000012, 101, DATE_FORMAT(CURDATE(), '%Y-%m-%d'), 5, 0, NOW(), 1),
  (1000012, 102, DATE_FORMAT(CURDATE(), '%x-W%v'), 8600, 0, NOW(), 1),
  (1000012, 103, 'once', 50000, 1, NOW(), 1),
  (1000012, 104, DATE_FORMAT(CURDATE(), '%Y-%m-%d'), 1, 0, NOW(), 1)
ON DUPLICATE KEY UPDATE amount=VALUES(amount), claimed_count=VALUES(claimed_count), updated_at=NOW();

INSERT INTO gacha_task.task_pass_progress (user_id, pass_id, xp, premium, updated_at, tenant_id)
VALUES (1000012, 201, 450, 1, NOW(), 1)
ON DUPLICATE KEY UPDATE xp=VALUES(xp), premium=VALUES(premium), updated_at=NOW();

INSERT INTO gacha_task.task_member (user_id, spend_minor, level, updated_at, tenant_id)
VALUES (1000012, 120000, 2, NOW(), 1)
ON DUPLICATE KEY UPDATE spend_minor=VALUES(spend_minor), level=VALUES(level), updated_at=NOW();
