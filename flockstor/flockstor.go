package main

import (
	"flag"
	"fmt"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, you've requested: %s\n", r.URL.Path)
}

func main() {

	port := flag.String("port", "8080", "port to listen on")
	flag.Parse()

	connectTo := flag.String("connect-to", "8080", "port to connect to another server on")
	flag.Parse()

	http.HandleFunc("/", helloHandler)

	fmt.Println("Starting server at port ", *port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", *port), nil); err != nil {
		panic(err)
	}

	connect(connectTo)
}

func connect(port *string) {
	// TODO: connect to something
}

func doSomething(x int) int {
	return x + 1
}
