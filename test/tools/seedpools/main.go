// seedpools 通过 gacha RPC 创建并发布三种玩法各 10 个真实赏池。
// 仅用于测试/演示环境。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	gachapb "lucky/apps/gacha/gacha"
	infinitepb "lucky/apps/gacha/infinite"
	matchpb "lucky/apps/gacha/match"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

const (
	uploadBase = "http://192.168.197.128:9321/console/v2/api/uploads/"
)

type product struct {
	SKU   int64
	Name  string
	Cost  int64 // 成本价，分
	Image string
}

var plush = []product{
	{800000016, "星黛露 2023 节日星愿 23cm 毛绒公仔", 12000, uploadBase + "product-01.png"},
	{800000017, "星黛露 2023 节日星愿 23英寸毛绒玩具", 25000, uploadBase + "product-02.png"},
	{800000018, "玲娜贝儿 春日限定毛绒公仔", 16000, uploadBase + "product-03.jpg"},
	{800000019, "可琦安 中秋限定毛绒公仔", 15000, uploadBase + "product-04.jpg"},
	{800000020, "达菲 冬日限定毛绒公仔", 14000, uploadBase + "product-05.jpg"},
	{800000021, "星黛露 迪士尼度假区限定毛绒", 12000, uploadBase + "product-06.jpg"},
	{800000022, "奥乐米拉 夏日限定毛绒", 11000, uploadBase + "product-07.jpg"},
}

var badges = []product{
	{800000023, "咒术回战 禅院真希 徽章", 1200, uploadBase + "product-08.png"},
	{800000024, "咒术回战 五条悟 徽章", 1200, uploadBase + "product-09.png"},
	{800000025, "咒术回战 夏油杰 徽章", 1200, uploadBase + "product-10.png"},
	{800000026, "咒术回战 七海建人 徽章", 1200, uploadBase + "product-11.png"},
	{800000027, "犬夜叉 弥勒 徽章", 900, uploadBase + "product-12.png"},
	{800000028, "犬夜叉 奈落 徽章", 900, uploadBase + "product-13.png"},
	{800000029, "犬夜叉 七宝 徽章", 900, uploadBase + "product-14.png"},
	{800000030, "犬夜叉 戈薇 徽章", 900, uploadBase + "product-15.png"},
	{800000031, "犬夜叉 杀生丸 徽章", 900, uploadBase + "product-16.png"},
}

var covers = []string{
	uploadBase + "product-01.png",
	uploadBase + "product-02.png",
	uploadBase + "product-03.jpg",
	uploadBase + "product-04.jpg",
	uploadBase + "product-05.jpg",
	uploadBase + "product-06.jpg",
	uploadBase + "product-07.jpg",
	uploadBase + "product-08.png",
	uploadBase + "product-09.png",
	uploadBase + "product-10.png",
}

func main() {
	addr := flag.String("addr", "192.168.197.128:9316", "gacha rpc address")
	tenant := flag.Int64("tenant", 1, "tenant id")
	flag.Parse()

	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, "x-tenant-id", fmt.Sprintf("%d", *tenant))

	gachaClient := gachapb.NewGachaClient(conn)
	infiniteClient := infinitepb.NewInfiniteClient(conn)
	matchClient := matchpb.NewMatchClient(conn)

	fmt.Println("== 吉祥赏 ==")
	for i, def := range gashaponDefs() {
		pool, err := createGashapon(ctx, gachaClient, def)
		if err != nil {
			fatal(fmt.Errorf("gashapon %d: %w", i+1, err))
		}
		fmt.Printf("gashapon %02d id=%d name=%q price=%d tickets=%d\n", i+1, pool.Id, pool.Name, pool.PriceFen, pool.TotalTickets)
	}
	fmt.Println("== 无限赏 ==")
	for i, def := range infiniteDefs() {
		pool, err := createInfinite(ctx, infiniteClient, def)
		if err != nil {
			fatal(fmt.Errorf("infinite %d: %w", i+1, err))
		}
		fmt.Printf("infinite %02d id=%d name=%q price=%d prizes=%d\n", i+1, pool.Id, pool.Name, pool.PriceFen, len(pool.Prizes))
	}
	fmt.Println("== 对对碰 ==")
	for i, def := range matchDefs() {
		pool, err := createMatch(ctx, matchClient, def)
		if err != nil {
			fatal(fmt.Errorf("match %d: %w", i+1, err))
		}
		fmt.Printf("match %02d id=%d name=%q price=%d rounds=%d maxPairs=%d\n", i+1, pool.Id, pool.Name, pool.PriceFen, pool.RoundsPerPurchase, pool.MaxPairCount)
	}
}

// ---------- 吉祥赏 ----------

type gashaponDef struct {
	Name         string
	PriceFen     int64
	TotalTickets int32
	BasePoints   int64
	Cover        string
	SP           []product
	Lucky        []product
}

func gashaponDefs() []gashaponDef {
	themes := []string{
		"星黛露的春日花园", "犬夜叉·战国徽章", "咒术回战·涩谷事变", "达菲与朋友·冬日旅行",
		"玲娜贝儿·甜梦派对", "迪士尼经典·毛绒收藏", "犬夜叉·奈落之城", "咒术回战·五条悟应援",
		"星黛露·星光游乐园", "全明星·豪华毛绒",
	}
	prices := []int64{590, 690, 990, 1290, 1590, 1990, 2390, 2990, 3590, 3990}
	tickets := []int32{1000, 1200, 1500, 2000, 2000, 2500, 3000, 3000, 4000, 5000}
	points := []int64{10, 10, 10, 10, 10, 10, 20, 20, 20, 30}
	out := make([]gashaponDef, 0, len(themes))
	for i := range themes {
		sp := make([]product, 5)
		for j := range sp {
			sp[j] = plush[(i+j)%len(plush)]
		}
		lucky := make([]product, 6)
		for j := range lucky {
			lucky[j] = plush[(i+j+1)%len(plush)]
		}
		out = append(out, gashaponDef{
			Name: themes[i], PriceFen: prices[i], TotalTickets: tickets[i],
			BasePoints: points[i], Cover: covers[i], SP: sp, Lucky: lucky,
		})
	}
	return out
}

func createGashapon(ctx context.Context, client gachapb.GachaClient, def gashaponDef) (*gachapb.Pool, error) {
	prizes := make([]*gachapb.Prize, 0, 12)
	index := int32(1)
	// 6 个 LUCKY 特别奖：不占普通票库存，由后台指派用户后命中。
	for _, item := range def.Lucky {
		prizes = append(prizes, &gachapb.Prize{
			PrizeIndex: index, Name: "幸运奖·" + item.Name, Grade: "LUCKY",
			Weight: 0, Quantity: 1, PrizeKind: gachapb.PrizeKind_PRIZE_KIND_GOODS,
			SkuId: item.SKU, ImageUrl: item.Image, SpecialKind: gachapb.SpecialKind_SPECIAL_KIND_LUCKY,
		})
		index++
	}
	// 5 个 SP 常规奖，约占 0.5% 库存/个。
	spQty := def.TotalTickets / 200
	if spQty < 5 {
		spQty = 5
	}
	for _, item := range def.SP {
		prizes = append(prizes, &gachapb.Prize{
			PrizeIndex: index, Name: item.Name, Grade: "SP",
			Weight: 15, Quantity: spQty, PrizeKind: gachapb.PrizeKind_PRIZE_KIND_GOODS,
			SkuId: item.SKU, ImageUrl: item.Image,
		})
		index++
	}
	// 剩余全部为积分保底奖，保证普通奖品数量之和等于总票数。
	baseQty := def.TotalTickets - spQty*5
	prizes = append(prizes, &gachapb.Prize{
		PrizeIndex: index, Name: fmt.Sprintf("%d 积分", def.BasePoints), Grade: "N",
		Weight: baseQty, Quantity: baseQty, PrizeKind: gachapb.PrizeKind_PRIZE_KIND_POINTS,
		PointsAmount: def.BasePoints,
	})

	cfg, _ := json.Marshal(map[string]any{
		"coverImage": def.Cover, "description": def.Name + " 吉祥赏",
		"periods": 1, "discount": 0, "tags": []string{"毛绒", "限定"},
	})
	resp, err := client.CreatePool(ctx, &gachapb.CreatePoolRequest{
		RequestId: fmt.Sprintf("seed-gashapon-%s", def.Name),
		Name:      def.Name, TotalTickets: def.TotalTickets, PriceFen: def.PriceFen,
		BucketCount: 10, ConfigJson: string(cfg), Prizes: prizes,
	})
	if err != nil {
		return nil, err
	}
	pub, err := client.PublishPool(ctx, &gachapb.PublishPoolRequest{
		PoolId: resp.Pool.Id, RequestId: fmt.Sprintf("publish-gashapon-%d", resp.Pool.Id),
	})
	if err != nil {
		return nil, err
	}
	return pub.Pool, nil
}

// ---------- 无限赏 ----------

type infiniteDef struct {
	Name     string
	PriceFen int64
	Stock    int32
	Cover    string
	Top      []product // 依次 6 个商品档位
	BasePts  int64
}

func infiniteDefs() []infiniteDef {
	themes := []string{
		"夏日奇遇·现金无限赏", "星愿补给·毛绒无限赏", "欧气派对·徽章无限赏", "幸运时刻·毛绒无限赏",
		"甜心盲盒·毛绒无限赏", "潮玩前线·徽章无限赏", "城市漫游·全品类无限赏", "毛绒派对·豪华无限赏",
		"惊喜制造·全品类无限赏", "限定收藏·豪华无限赏",
	}
	prices := []int64{590, 690, 990, 990, 1290, 1590, 1990, 2390, 2990, 3990}
	stocks := []int32{1500, 1600, 1800, 2000, 2000, 2200, 2500, 2800, 3000, 3200}
	points := []int64{10, 10, 10, 10, 20, 20, 20, 30, 30, 30}
	out := make([]infiniteDef, 0, len(themes))
	for i := range themes {
		top := []product{
			plush[(i+1)%len(plush)],
			plush[(i+2)%len(plush)],
			plush[(i+3)%len(plush)],
			badges[i%len(badges)],
			badges[(i+3)%len(badges)],
			badges[(i+6)%len(badges)],
		}
		out = append(out, infiniteDef{
			Name: themes[i], PriceFen: prices[i], Stock: stocks[i],
			Cover: covers[i], Top: top, BasePts: points[i],
		})
	}
	return out
}

func createInfinite(ctx context.Context, client infinitepb.InfiniteClient, def infiniteDef) (*infinitepb.Pool, error) {
	q := []int32{
		1,
		maxInt32(1, def.Stock/1000),
		maxInt32(2, def.Stock/400),
		maxInt32(5, def.Stock/200),
		maxInt32(10, def.Stock/50),
		maxInt32(20, def.Stock/20),
	}
	var used int32
	for _, n := range q {
		used += n
	}
	baseQty := def.Stock - used
	if baseQty <= 0 {
		return nil, fmt.Errorf("invalid stock plan: stock=%d goods=%d", def.Stock, used)
	}
	prizes := make([]*infinitepb.Prize, 0, 7)
	for i, item := range def.Top {
		prizes = append(prizes, &infinitepb.Prize{
			PrizeIndex: int32(i + 1), Name: item.Name, Grade: gradeFor(i),
			Weight: q[i], StockMode: infinitepb.StockMode_STOCK_MODE_FINITE,
			Quantity: q[i], Remaining: q[i],
			PrizeKind: infinitepb.PrizeKind_PRIZE_KIND_GOODS,
			SkuId:     item.SKU, ImageUrl: item.Image,
		})
	}
	prizes = append(prizes, &infinitepb.Prize{
		PrizeIndex: 7, Name: fmt.Sprintf("%d 积分", def.BasePts), Grade: "N",
		Weight: baseQty, StockMode: infinitepb.StockMode_STOCK_MODE_FINITE,
		Quantity: baseQty, Remaining: baseQty,
		PrizeKind: infinitepb.PrizeKind_PRIZE_KIND_POINTS, PointsAmount: def.BasePts,
	})
	cfg, _ := json.Marshal(map[string]any{
		"coverImage": def.Cover, "description": def.Name,
		"periods": 1, "discount": 0, "tags": []string{"无限赏", "限定"},
		"sinceLastBox": 0, "sinceLastSuper": 0,
	})
	resp, err := client.CreatePool(ctx, &infinitepb.CreatePoolRequest{
		RequestId: fmt.Sprintf("seed-infinite-%s", def.Name),
		Name:      def.Name, PriceFen: def.PriceFen, ConfigJson: string(cfg), Prizes: prizes,
	})
	if err != nil {
		return nil, err
	}
	pub, err := client.PublishPool(ctx, &infinitepb.PoolKeyRequest{
		PoolId: resp.Pool.Id, RequestId: fmt.Sprintf("publish-infinite-%d", resp.Pool.Id),
	})
	if err != nil {
		return nil, err
	}
	return pub.Pool, nil
}

func gradeFor(i int) string {
	switch i {
	case 0:
		return "SSR"
	case 1:
		return "SR"
	case 2:
		return "R"
	default:
		return "N"
	}
}

// ---------- 对对碰 ----------

type matchDef struct {
	Name     string
	PriceFen int64
	Cover    string
	BasePts  int64
	Nine     product
	Twelve   product
	Fourteen product
}

func matchDefs() []matchDef {
	names := []string{
		"欧气翻牌", "星愿配对", "甜蜜碰碰", "潮玩连连看", "幸运对对碰",
		"吉运翻翻乐", "盲盒派对", "好运成双", "惊喜配对", "限定收藏",
	}
	prices := []int64{990, 990, 1990, 1990, 2990, 2990, 4990, 4990, 1290, 2390}
	points := []int64{10, 10, 20, 20, 20, 20, 30, 30, 10, 20}
	out := make([]matchDef, 0, len(names))
	for i := range names {
		out = append(out, matchDef{
			Name: names[i], PriceFen: prices[i], Cover: covers[i], BasePts: points[i],
			Nine:     badges[(i+1)%len(badges)],
			Twelve:   plush[(i+4)%len(plush)],
			Fourteen: plush[(i+1)%len(plush)],
		})
	}
	return out
}

func createMatch(ctx context.Context, client matchpb.MatchClient, def matchDef) (*matchpb.Pool, error) {
	prizes := []*matchpb.Prize{
		{
			PrizeIndex: 1, TotalPairCount: 0, Name: fmt.Sprintf("%d 积分", def.BasePts), Grade: "N",
			PrizeKind: matchpb.PrizeKind_PRIZE_KIND_POINTS, PointsAmount: def.BasePts,
			Quantity: 1000, Remaining: 1000,
		},
		{
			PrizeIndex: 2, TotalPairCount: 3, Name: fmt.Sprintf("%d 积分", def.BasePts*2), Grade: "E",
			PrizeKind: matchpb.PrizeKind_PRIZE_KIND_POINTS, PointsAmount: def.BasePts * 2,
			Quantity: 600, Remaining: 600,
		},
		{
			PrizeIndex: 3, TotalPairCount: 6, Name: fmt.Sprintf("%d 积分", def.BasePts*3), Grade: "D",
			PrizeKind: matchpb.PrizeKind_PRIZE_KIND_POINTS, PointsAmount: def.BasePts * 3,
			Quantity: 300, Remaining: 300,
		},
		{
			PrizeIndex: 4, TotalPairCount: 9, Name: def.Nine.Name, Grade: "C",
			PrizeKind: matchpb.PrizeKind_PRIZE_KIND_GOODS, SkuId: def.Nine.SKU, ImageUrl: def.Nine.Image,
			Quantity: 100, Remaining: 100,
		},
		{
			PrizeIndex: 5, TotalPairCount: 12, Name: def.Twelve.Name, Grade: "B",
			PrizeKind: matchpb.PrizeKind_PRIZE_KIND_GOODS, SkuId: def.Twelve.SKU, ImageUrl: def.Twelve.Image,
			Quantity: 20, Remaining: 20,
		},
		{
			PrizeIndex: 6, TotalPairCount: 14, Name: def.Fourteen.Name, Grade: "A",
			PrizeKind: matchpb.PrizeKind_PRIZE_KIND_GOODS, SkuId: def.Fourteen.SKU, ImageUrl: def.Fourteen.Image,
			Quantity: 5, Remaining: 5,
		},
	}
	cfg, _ := json.Marshal(matchConfigJSON(def.Cover))
	resp, err := client.CreatePool(ctx, &matchpb.CreatePoolRequest{
		RequestId: fmt.Sprintf("seed-match-%s", def.Name),
		Name:      def.Name, PriceFen: def.PriceFen, RoundsPerPurchase: 1, MaxPairCount: 14,
		ConfigJson: string(cfg), Prizes: prizes,
	})
	if err != nil {
		return nil, err
	}
	pub, err := client.PublishPool(ctx, &matchpb.PoolKeyRequest{
		PoolId: resp.Pool.Id, RequestId: fmt.Sprintf("publish-match-%d", resp.Pool.Id),
	})
	if err != nil {
		return nil, err
	}
	return pub.Pool, nil
}

func matchConfigJSON(cover string) map[string]any {
	faces := make([]map[string]any, 0, 9)
	for i := 1; i <= 9; i++ {
		faces = append(faces, map[string]any{
			"name": fmt.Sprintf("卡面 %02d", i), "patternId": i,
			"imageUrl": fmt.Sprintf("%smm-face-%d.png", uploadBase, i),
		})
	}
	return map[string]any{
		"coverImage": cover,
		"backPresets": []map[string]any{
			{"name": "卡背 1", "presetId": 1, "backImageUrl": uploadBase + "mm-back-1.png", "faceBackgroundImageUrl": uploadBase + "mm-back-1-pair.png"},
			{"name": "卡背 2", "presetId": 2, "backImageUrl": uploadBase + "mm-back-2.png", "faceBackgroundImageUrl": uploadBase + "mm-back-2-pair.png"},
		},
		"facePresets": []map[string]any{
			{"name": "默认", "presetId": 1, "faces": faces},
		},
		"maxPairCount": 14, "roundsPerPurchase": 1,
		"defaultBackPresetId": 1, "defaultFacePresetId": 1,
		"kingRewardCentiPoints": 139, "kingPrizeTotalPairCount": 0,
	}
}

func maxInt32(a, b int32) int32 {
	if a > b {
		return a
	}
	return b
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
