package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os/signal"
	"syscall"
	"time"

	pb "github.com/asdf8601/grpc-demo/demo/v1"

	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
)

func dial(addr string) (*grpc.ClientConn, error) {
	return grpc.Dial(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                30 * time.Second,
			Timeout:             10 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.WithConnectParams(grpc.ConnectParams{
			Backoff: backoff.Config{
				BaseDelay:  1 * time.Second,
				Multiplier: 1.6,
				MaxDelay:   2 * time.Minute,
			},
			MinConnectTimeout: 5 * time.Second,
		}),
	)
}

func main() {
	addr := "localhost:50051"

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	conn, err := dial(addr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	c := pb.NewDemoClient(conn)

	if err := doSayHello(ctx, c, "Max"); err != nil {
		log.Printf("SayHello error: %v", err)
	}
	if err := doSayHello(ctx, c, "Maria"); err != nil {
		log.Printf("SayHello error: %v", err)
	}
	if err := doSayHello(ctx, c, "a"); err != nil {
		log.Printf("SayHello error: %v", err)
	}

	// if err := doSubscribe(ctx, c, topic); err != nil {
	// 	log.Printf("Subscribe error: %v", err)
	// }
	//
	// if err := doChat(ctx, c); err != nil {
	// 	log.Printf("Chat error: %v", err)
	// }
}

func doSayHello(parent context.Context, c pb.DemoClient, name string) error {
	ctx, cancel := context.WithTimeout(parent, 1*time.Second)
	defer cancel()

	ctx = metadata.AppendToOutgoingContext(ctx, "x-request-id", "cli-1234")
	req := &pb.HelloRequest{Name: name}
	resp, err := c.SayHello(ctx, req)
	if err != nil {
		log.Printf("SayHello error: %v", err)
		return err
	}
	fmt.Printf("SayHello: %v\n", resp.Message)
	return nil
}

func doSubscribe(parent context.Context, c pb.DemoClient, topic string) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	req := &pb.SubscribeRequest{Topic: topic, FromUnixMs: 0}
	stream, err := c.Subscribe(ctx, req)
	if err != nil {
		return err
	}

	for {
		ev, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		fmt.Printf("Event: %v %v %v", ev.Id, ev.Data, ev.TsUnixMs)
	}
	return nil
}

func doChat(parent context.Context, c pb.DemoClient) error {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()

	stream, err := c.Chat(ctx)
	if err != nil {
		return err
	}

	g, gctx := errgroup.WithContext(ctx)
	out := make(chan *pb.ChatMessage, 16)

	g.Go(func() error {
		defer func() { _ = stream.CloseSend() }()
		for {
			select {
			case <-gctx.Done():
				return gctx.Err()
			case msg, ok := <-out:
				if !ok {
					return nil
				}

				if err := stream.Send(msg); err != nil {
					return err
				}
			}
		}
	})

	g.Go(func() error {
		defer close(out)
		for seq := int64(1); seq <= 10; seq++ {
			select {
			case <-gctx.Done():
				return gctx.Err()
			case out <- &pb.ChatMessage{Seq: seq, Payload: &pb.ChatMessage_Text{Text: "ping"}}:
			}
		}
		return nil
	})

	if err := g.Wait(); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
