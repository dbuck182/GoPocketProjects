package main

import (
	"flag"
	"fmt"
	"net/http"
)

func heartBeat(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "alive\n")
	fmt.Print("heartbeat here")
}

func greetings(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "<h1>Hello there!</h1>\n")
}

func main() {
	port := flag.Int("port", 1025, "A port for the server")
	flag.Parse()
	fmt.Println("Listening on Port: ", *port)

	http.HandleFunc("/heartBeat", heartBeat)
	http.HandleFunc("/greetings", greetings)
	portStr := fmt.Sprintf(":%v", *port)
	http.NotFoundHandler()

	http.ListenAndServe(portStr, nil)

}
