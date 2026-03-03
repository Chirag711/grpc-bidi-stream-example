package main

import (
	"fmt"
	pb "grpc-bidi-stream-example/pkg/proto"
	"io"
	"log"
	"net"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedTotalServiceServer
}

func (s *server) CalculateTotal(stream pb.TotalService_CalculateTotalServer) error {
	var sum int32 = 0
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			fmt.Println("Client finish sending...")
			return nil
		}
		if err != nil {
			return nil
		}
		number := req.GetNumber()
		sum += number
		fmt.Println("Received : ", number, "current sum is ", sum)
		res := &pb.TotalResponse{
			Total: sum,
		}
		if err := stream.Send(res); err != nil {
			return err
		}
	}
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("fail to listen %v", err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterTotalServiceServer(grpcServer, &server{})

	fmt.Println("bidi server is running...")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("fail to serve %v", err)
	}
}
