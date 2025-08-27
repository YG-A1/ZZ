package grpc

import (
	"flag"
	"fmt"
	"google.golang.org/grpc"
	"log"
	"net"
)

func Register(host string, port int, call func(server *grpc.Server)) {
	flag.Parse()
	lis, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	call(s)
	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
