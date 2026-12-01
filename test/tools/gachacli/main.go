package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"lucky/apps/gacha/gacha"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9316", "gacha-rpc address")
	tenant := flag.Int64("tenant", 1, "tenant id")
	cmd := flag.String("cmd", "getpool", "getpool|listpools|reserve|draw|getorder|release")
	requestID := flag.String("request", "", "request id")
	poolID := flag.Int64("pool", 1000001, "pool id")
	userID := flag.Int64("user", 1001, "user id")
	count := flag.Int("count", 1, "count")
	method := flag.Int("method", 1, "payment method: 1 wallet 2 alipay 3 wechat 4 bank")
	paymentID := flag.String("payment", "", "payment id")
	reason := flag.String("reason", "manual release", "release reason")
	pageSize := flag.Int("page-size", 20, "page size")
	pageToken := flag.String("page-token", "", "page token")
	flag.Parse()

	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fatal(err)
	}
	defer conn.Close()
	client := gacha.NewGachaClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, "x-tenant-id", fmt.Sprintf("%d", *tenant))

	var resp proto.Message
	switch *cmd {
	case "getpool":
		resp, err = client.GetPool(ctx, &gacha.GetPoolRequest{PoolId: *poolID})
	case "listpools":
		resp, err = client.ListPools(ctx, &gacha.ListPoolsRequest{PageSize: int32(*pageSize), PageToken: *pageToken})
	case "reserve":
		resp, err = client.Reserve(ctx, &gacha.ReserveRequest{
			RequestId: *requestID, PoolId: *poolID, UserId: *userID,
			Count: int32(*count), PaymentMethod: gacha.PaymentMethod(*method),
		})
	case "draw":
		resp, err = client.Draw(ctx, &gacha.DrawRequest{RequestId: *requestID, UserId: *userID, PaymentId: *paymentID})
	case "getorder":
		resp, err = client.GetOrder(ctx, &gacha.GetOrderRequest{RequestId: *requestID, UserId: *userID})
	case "release":
		resp, err = client.Release(ctx, &gacha.ReleaseRequest{RequestId: *requestID, Reason: *reason})
	default:
		fatal(fmt.Errorf("unknown cmd %q", *cmd))
	}
	if err != nil {
		fatal(err)
	}
	b, err := protojson.MarshalOptions{Multiline: true, EmitUnpopulated: true}.Marshal(resp)
	if err != nil {
		fatal(err)
	}
	fmt.Println(string(b))
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
