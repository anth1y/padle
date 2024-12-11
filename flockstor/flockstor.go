// Copyright 2024 The Flock Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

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
	"google.golang.org/grpc/credentials/insecure"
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

	port := flag.Int("port", 8080, "port to listen on")
	connectTo := flag.Int("connect-to", 8149, "port to connect to another server on")
	flag.Parse()

	// http.HandleFunc("/", helloHandler)

	fmt.Println("Starting server at port ", *port)
	// if err := http.ListenAndServe(fmt.Sprintf(":%s", *port), nil); err != nil {
	// 	panic(err)
	// }

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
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

	if *port != 0 {
		connect(connectTo)
	}

	// Block forever
	for true {
	}
}

func connect(port *int) {
	requestURL := fmt.Sprintf("http://localhost:%d", port)
	http.Get(requestURL)
	fmt.Printf("Connecting to server at port %d", *port)
	conn, err := grpc.NewClient(fmt.Sprintf("localhost:%d", *port), grpc.WithTransportCredentials(insecure.NewCredentials()))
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
