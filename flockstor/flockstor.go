package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/RocketryLabs/flock/flockstor/protobuf/protobuf"
	"google.golang.org/grpc"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, you've requested: %s\n", r.URL.Path)
}

type server struct {
	protobuf.UnimplementedHelloServiceServer
}

func (s *server) SayHello(ctx context.Context, in *protobuf.HelloRequest) (*protobuf.HelloResponse, error) {
	return &protobuf.HelloResponse{Reply: "Hello " + in.Greeting}, nil
}

func main() {

	port := flag.String("port", "8080", "port to listen on")
	connectTo := flag.String("connect-to", "", "port to connect to another server on")
	flag.Parse()

	// http.HandleFunc("/", helloHandler)

	fmt.Println("Starting server at port ", *port)
	// if err := http.ListenAndServe(fmt.Sprintf(":%s", *port), nil); err != nil {
	// 	panic(err)
	// }

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", *port))
	if err != nil {
		panic(err)
	}

	s := grpc.NewServer()
	protobuf.RegisterHelloServiceServer(s, &server{})

	go func() {
		if err := s.Serve(lis); err != nil {
			panic(err)
		}
	}()

	if *port != "" {
		connect(connectTo)
	}

	// Block forever
	for true {
	}
}

func connect(port *string) {
	// TODO: connect to something

	// Set up a connection to the server.
	fmt.Println("Connecting to server at port ", *port)
	conn, err := grpc.Dial(fmt.Sprintf("localhost:%s", *port), grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		fmt.Printf("did not connect: %v", err)
		os.Exit(1)
	}
	defer conn.Close()
	c := protobuf.NewHelloServiceClient(conn)

	// Contact the server and print out its response.
	name := "defaultName"
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	r, err := c.SayHello(ctx, &protobuf.HelloRequest{Greeting: name})
	if err != nil {
		fmt.Printf("could not greet: %v", err)
		os.Exit(1)
	}
	fmt.Printf("Greeting: %s", r.GetReply())
}

func doSomething(x int) int {
	return x + 1
}
