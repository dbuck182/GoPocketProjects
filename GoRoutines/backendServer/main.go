package main

import (
	"flag"
	"fmt"
	"net/http"
)

func heartBeat(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "alive\n")
}

func greetings(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "Hello there!\n")
}

func main() {
	port := flag.Int("port", 1025, "A port for the server")
	flag.Parse()
	fmt.Println("Listening on Port: ", *port)

	http.HandleFunc("/heartBeat", heartBeat)
	portStr := fmt.Sprintf(":%v", *port)

	http.ListenAndServe(portStr, nil)

}
