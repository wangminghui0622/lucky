package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"lucky/apps/trade/trade"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9313", "trade-rpc address")
	tenant := flag.Int64("tenant", 1, "tenant id")
	cmd := flag.String("cmd", "buy", "buy|getorder|cancel")
	requestID := flag.String("request", "", "request id")
	poolID := flag.Int64("pool", 1000001, "pool id")
	userID := flag.Int64("user", 9999, "user id")
	count := flag.Int("count", 1, "count")
	method := flag.Int("method", 1, "1 wallet 2 alipay 3 wechat 4 bank")
	reason := flag.String("reason", "manual cancel", "cancel reason")
	flag.Parse()

	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fatal(err)
	}
	defer conn.Close()
	client := trade.NewTradeClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, "x-tenant-id", fmt.Sprintf("%d", *tenant))

	var resp proto.Message
	switch *cmd {
	case "buy":
		resp, err = client.Buy(ctx, &trade.BuyRequest{
			RequestId: *requestID, UserId: *userID, PoolId: *poolID,
			Count: int32(*count), PaymentMethod: trade.PaymentMethod(*method),
		})
	case "getorder":
		resp, err = client.GetOrder(ctx, &trade.GetOrderRequest{RequestId: *requestID, UserId: *userID})
	case "cancel":
		resp, err = client.CancelOrder(ctx, &trade.CancelOrderRequest{RequestId: *requestID, Reason: *reason})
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
