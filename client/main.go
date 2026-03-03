package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	pb "grpc-bidi-stream-example/pkg/proto"

	"google.golang.org/grpc"
)

const timeOut = time.Second * 5

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())

	if err != nil {
		log.Fatalf("Connectin faild... %v", err)
	}

	defer conn.Close()

	client := pb.NewTotalServiceClient(conn)

	stream, err := client.CalculateTotal(context.Background())

	if err != nil {
		log.Fatalf("error starting stream %v", err)
	}

	done := make(chan bool)

	go func() {
		for {
			res, err := stream.Recv()
			if err != io.EOF {
				done <- true
				return
			}

			if err != nil {
				log.Fatalf("Receive error %v", err)
			}
			fmt.Println("Server total", res.GetTotal())
		}
	}()

	numbers := []int32{23, 4, 5}
	for _, num := range numbers {
		fmt.Println("Sending :", num)
		stream.Send(&pb.TotalRequest{
			Number: num,
		})
		time.Sleep(time.Second * 1)
	}

	stream.CloseSend()

	<-done
}
