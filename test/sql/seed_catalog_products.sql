-- 真实环境商品样例（IP/品牌/系列/商品）
SET NAMES utf8mb4;
USE gacha_catalog;

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

/*!40000 ALTER TABLE `catalog_ips` DISABLE KEYS */;
REPLACE INTO `catalog_ips` (`id`, `name`, `sort_weight`, `created_at`, `updated_at`, `tenant_id`) VALUES (30001,'迪士尼',100,'2026-12-02 04:12:43.864','2026-12-02 04:12:43.864',1),(30002,'犬夜叉',90,'2026-12-02 04:12:43.902','2026-12-02 04:12:43.902',1),(30003,'咒术回战',80,'2026-12-02 04:12:43.937','2026-12-02 04:12:43.937',1);
/*!40000 ALTER TABLE `catalog_ips` ENABLE KEYS */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

/*!40000 ALTER TABLE `catalog_brands` DISABLE KEYS */;
REPLACE INTO `catalog_brands` (`id`, `name`, `logo`, `created_at`, `updated_at`, `tenant_id`) VALUES (1001,'Disney','','2026-12-02 04:12:43.976','2026-12-02 04:12:43.976',1),(1002,'Sunrise','','2026-12-02 04:12:44.006','2026-12-02 04:12:44.006',1),(1003,'MAPPA','','2026-12-02 04:12:44.035','2026-12-02 04:12:44.035',1);
/*!40000 ALTER TABLE `catalog_brands` ENABLE KEYS */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

/*!40000 ALTER TABLE `catalog_series` DISABLE KEYS */;
REPLACE INTO `catalog_series` (`id`, `name`, `brand_id`, `sort_weight`, `created_at`, `updated_at`, `tenant_id`) VALUES (6000001,'星黛露系列',1001,100,'2026-12-02 04:12:44.069','2026-12-02 04:12:44.069',1),(6000002,'玲娜贝儿系列',1001,90,'2026-12-02 04:12:44.104','2026-12-02 04:12:44.104',1),(6000003,'达菲家族系列',1001,80,'2026-12-02 04:12:44.132','2026-12-02 04:12:44.132',1),(6000004,'犬夜叉徽章系列',1002,70,'2026-12-02 04:12:44.176','2026-12-02 04:12:44.176',1),(6000005,'咒术回战徽章系列',1003,60,'2026-12-02 04:12:44.206','2026-12-02 04:12:44.206',1);
/*!40000 ALTER TABLE `catalog_series` ENABLE KEYS */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

/*!40000 ALTER TABLE `products` DISABLE KEYS */;
REPLACE INTO `products` (`id`, `product_code`, `title`, `status`, `version`, `ip_id`, `brand_id`, `series_id`, `sale_type`, `shipped_quantity`, `cost_amount_minor`, `cover_url`, `admin_json`, `created_at`, `updated_at`, `tenant_id`) VALUES (800000016,'P900000001','星黛露 2023 节日星愿 23cm 毛绒公仔',2,1,30001,1001,6000001,'IN_STOCK',0,12000,'http://192.168.197.128:9321/console/v2/api/uploads/3a2d2d0af33602ed6465dd725a2b7028.png','{\"totalStock\":50,\"frozenStock\":0,\"saleAmountMinor\":29900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/3a2d2d0af33602ed6465dd725a2b7028.png\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/3a2d2d0af33602ed6465dd725a2b7028.png\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/3a2d2d0af33602ed6465dd725a2b7028.png\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"聚酯纤维\"},{\"name\":\"包装\",\"value\":\"官方礼盒\"}]}','2026-12-02 04:12:44.246','2026-12-02 04:13:08.366',1),(800000017,'P900000002','星黛露 2023 节日星愿 23英寸毛绒玩具',2,1,30001,1001,6000001,'IN_STOCK',0,25000,'http://192.168.197.128:9321/console/v2/api/uploads/2de86f99e77041ee1c40d772e6e38831.png','{\"totalStock\":20,\"frozenStock\":0,\"saleAmountMinor\":59900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/2de86f99e77041ee1c40d772e6e38831.png\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/2de86f99e77041ee1c40d772e6e38831.png\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/2de86f99e77041ee1c40d772e6e38831.png\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"聚酯纤维\"},{\"name\":\"包装\",\"value\":\"官方礼盒\"}]}','2026-12-02 04:12:44.299','2026-12-02 04:13:08.366',1),(800000018,'P900000003','玲娜贝儿 春日限定毛绒公仔',2,1,30001,1001,6000002,'IN_STOCK',0,16000,'http://192.168.197.128:9321/console/v2/api/uploads/bdab202f21d3a735e264aeb0ca6a873f.jpg','{\"totalStock\":40,\"frozenStock\":0,\"saleAmountMinor\":39900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/bdab202f21d3a735e264aeb0ca6a873f.jpg\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/bdab202f21d3a735e264aeb0ca6a873f.jpg\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/bdab202f21d3a735e264aeb0ca6a873f.jpg\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"聚酯纤维\"},{\"name\":\"包装\",\"value\":\"官方礼盒\"}]}','2026-12-02 04:12:44.333','2026-12-02 04:13:08.366',1),(800000019,'P900000004','可琦安 中秋限定毛绒公仔',2,1,30001,1001,6000003,'IN_STOCK',0,15000,'http://192.168.197.128:9321/console/v2/api/uploads/36ce9b509ed2413af5884b98c2301424.jpg','{\"totalStock\":35,\"frozenStock\":0,\"saleAmountMinor\":35900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/36ce9b509ed2413af5884b98c2301424.jpg\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/36ce9b509ed2413af5884b98c2301424.jpg\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/36ce9b509ed2413af5884b98c2301424.jpg\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"聚酯纤维\"},{\"name\":\"包装\",\"value\":\"官方礼盒\"}]}','2026-12-02 04:12:44.371','2026-12-02 04:13:08.366',1),(800000020,'P900000005','达菲 冬日限定毛绒公仔',2,1,30001,1001,6000003,'IN_STOCK',0,14000,'http://192.168.197.128:9321/console/v2/api/uploads/fb1d87f10ec61a985d4e32750c426fcd.jpg','{\"totalStock\":45,\"frozenStock\":0,\"saleAmountMinor\":32900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/fb1d87f10ec61a985d4e32750c426fcd.jpg\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/fb1d87f10ec61a985d4e32750c426fcd.jpg\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/fb1d87f10ec61a985d4e32750c426fcd.jpg\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"聚酯纤维\"},{\"name\":\"包装\",\"value\":\"官方礼盒\"}]}','2026-12-02 04:12:44.408','2026-12-02 04:13:08.366',1),(800000021,'P900000006','星黛露 迪士尼度假区限定毛绒',2,1,30001,1001,6000001,'IN_STOCK',0,12000,'http://192.168.197.128:9321/console/v2/api/uploads/36ffa78c56e5a89ab9603b92e7ec7c96.jpg','{\"totalStock\":50,\"frozenStock\":0,\"saleAmountMinor\":29900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/36ffa78c56e5a89ab9603b92e7ec7c96.jpg\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/36ffa78c56e5a89ab9603b92e7ec7c96.jpg\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/36ffa78c56e5a89ab9603b92e7ec7c96.jpg\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"聚酯纤维\"},{\"name\":\"包装\",\"value\":\"官方礼盒\"}]}','2026-12-02 04:12:44.442','2026-12-02 04:13:08.366',1),(800000022,'P900000007','奥乐米拉 夏日限定毛绒',2,1,30001,1001,6000003,'IN_STOCK',0,11000,'http://192.168.197.128:9321/console/v2/api/uploads/1ee9a84ba2e055a10f9ffc2c64f93698.jpg','{\"totalStock\":60,\"frozenStock\":0,\"saleAmountMinor\":27900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/1ee9a84ba2e055a10f9ffc2c64f93698.jpg\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/1ee9a84ba2e055a10f9ffc2c64f93698.jpg\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/1ee9a84ba2e055a10f9ffc2c64f93698.jpg\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"聚酯纤维\"},{\"name\":\"包装\",\"value\":\"官方礼盒\"}]}','2026-12-02 04:12:44.480','2026-12-02 04:13:08.366',1),(800000023,'P900000008','咒术回战 禅院真希 徽章',2,1,30003,1003,6000005,'IN_STOCK',0,1200,'http://192.168.197.128:9321/console/v2/api/uploads/b78c79af235172c9a15f8bb9d4738c53.png','{\"totalStock\":200,\"frozenStock\":0,\"saleAmountMinor\":3900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/b78c79af235172c9a15f8bb9d4738c53.png\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/b78c79af235172c9a15f8bb9d4738c53.png\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/b78c79af235172c9a15f8bb9d4738c53.png\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"马口铁\"},{\"name\":\"尺寸\",\"value\":\"约 58mm\"}]}','2026-12-02 04:12:44.515','2026-12-02 04:13:08.366',1),(800000024,'P900000009','咒术回战 五条悟 徽章',2,1,30003,1003,6000005,'IN_STOCK',0,1200,'http://192.168.197.128:9321/console/v2/api/uploads/a3c447f3a342f5607160e757637c7208.png','{\"totalStock\":200,\"frozenStock\":0,\"saleAmountMinor\":3900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/a3c447f3a342f5607160e757637c7208.png\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/a3c447f3a342f5607160e757637c7208.png\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/a3c447f3a342f5607160e757637c7208.png\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"马口铁\"},{\"name\":\"尺寸\",\"value\":\"约 58mm\"}]}','2026-12-02 04:12:44.548','2026-12-02 04:13:08.366',1),(800000025,'P900000010','咒术回战 夏油杰 徽章',2,1,30003,1003,6000005,'IN_STOCK',0,1200,'http://192.168.197.128:9321/console/v2/api/uploads/77b49a2bf7587db3f75ea52e4222b6e3.png','{\"totalStock\":180,\"frozenStock\":0,\"saleAmountMinor\":3900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/77b49a2bf7587db3f75ea52e4222b6e3.png\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/77b49a2bf7587db3f75ea52e4222b6e3.png\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/77b49a2bf7587db3f75ea52e4222b6e3.png\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"马口铁\"},{\"name\":\"尺寸\",\"value\":\"约 58mm\"}]}','2026-12-02 04:12:44.587','2026-12-02 04:13:08.366',1),(800000026,'P900000011','咒术回战 七海建人 徽章',2,1,30003,1003,6000005,'IN_STOCK',0,1200,'http://192.168.197.128:9321/console/v2/api/uploads/25309e761bdd09547731e57a5bd9df96.png','{\"totalStock\":180,\"frozenStock\":0,\"saleAmountMinor\":3900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/25309e761bdd09547731e57a5bd9df96.png\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/25309e761bdd09547731e57a5bd9df96.png\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/25309e761bdd09547731e57a5bd9df96.png\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"马口铁\"},{\"name\":\"尺寸\",\"value\":\"约 58mm\"}]}','2026-12-02 04:12:44.622','2026-12-02 04:13:08.366',1),(800000027,'P900000012','犬夜叉 弥勒 徽章',2,1,30002,1002,6000004,'IN_STOCK',0,900,'http://192.168.197.128:9321/console/v2/api/uploads/bbd8218255ad9059cc7c08767820567f.png','{\"totalStock\":250,\"frozenStock\":0,\"saleAmountMinor\":2900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/bbd8218255ad9059cc7c08767820567f.png\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/bbd8218255ad9059cc7c08767820567f.png\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/bbd8218255ad9059cc7c08767820567f.png\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"马口铁\"},{\"name\":\"尺寸\",\"value\":\"约 58mm\"}]}','2026-12-02 04:12:44.662','2026-12-02 04:13:08.366',1),(800000028,'P900000013','犬夜叉 奈落 徽章',2,1,30002,1002,6000004,'IN_STOCK',0,900,'http://192.168.197.128:9321/console/v2/api/uploads/b44b63044fc2255c9474eaa3237d0820.png','{\"totalStock\":250,\"frozenStock\":0,\"saleAmountMinor\":2900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/b44b63044fc2255c9474eaa3237d0820.png\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/b44b63044fc2255c9474eaa3237d0820.png\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/b44b63044fc2255c9474eaa3237d0820.png\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"马口铁\"},{\"name\":\"尺寸\",\"value\":\"约 58mm\"}]}','2026-12-02 04:12:44.696','2026-12-02 04:13:08.366',1),(800000029,'P900000014','犬夜叉 七宝 徽章',2,1,30002,1002,6000004,'IN_STOCK',0,900,'http://192.168.197.128:9321/console/v2/api/uploads/b839b556d56d805ca63e89ca66a93bbd.png','{\"totalStock\":250,\"frozenStock\":0,\"saleAmountMinor\":2900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/b839b556d56d805ca63e89ca66a93bbd.png\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/b839b556d56d805ca63e89ca66a93bbd.png\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/b839b556d56d805ca63e89ca66a93bbd.png\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"马口铁\"},{\"name\":\"尺寸\",\"value\":\"约 58mm\"}]}','2026-12-02 04:12:44.728','2026-12-02 04:13:08.366',1),(800000030,'P900000015','犬夜叉 戈薇 徽章',2,1,30002,1002,6000004,'IN_STOCK',0,900,'http://192.168.197.128:9321/console/v2/api/uploads/9ce43c655b9254e3511bc83c15be7ef3.png','{\"totalStock\":250,\"frozenStock\":0,\"saleAmountMinor\":2900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/9ce43c655b9254e3511bc83c15be7ef3.png\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/9ce43c655b9254e3511bc83c15be7ef3.png\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/9ce43c655b9254e3511bc83c15be7ef3.png\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"马口铁\"},{\"name\":\"尺寸\",\"value\":\"约 58mm\"}]}','2026-12-02 04:12:44.770','2026-12-02 04:13:08.366',1),(800000031,'P900000016','犬夜叉 杀生丸 徽章',2,1,30002,1002,6000004,'IN_STOCK',0,900,'http://192.168.197.128:9321/console/v2/api/uploads/ccfc32c25e556cff5fef9db2f6eca5f9.png','{\"totalStock\":250,\"frozenStock\":0,\"saleAmountMinor\":2900,\"halfBodyImage\":\"http://192.168.197.128:9321/console/v2/api/uploads/ccfc32c25e556cff5fef9db2f6eca5f9.png\",\"thumbUrl\":\"http://192.168.197.128:9321/console/v2/api/uploads/ccfc32c25e556cff5fef9db2f6eca5f9.png\",\"detailIntro\":\"官方正版周边，实物拍摄，满 99 元包邮。\",\"detailImages\":[\"http://192.168.197.128:9321/console/v2/api/uploads/ccfc32c25e556cff5fef9db2f6eca5f9.png\"],\"detailParams\":[{\"name\":\"材质\",\"value\":\"马口铁\"},{\"name\":\"尺寸\",\"value\":\"约 58mm\"}]}','2026-12-02 04:12:44.809','2026-12-02 04:13:08.366',1);
/*!40000 ALTER TABLE `products` ENABLE KEYS */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;
