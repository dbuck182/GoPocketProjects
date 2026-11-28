package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"
)

type server struct {
	address string
	alive   bool
}

type WorkerPool struct {
	mu      sync.Mutex
	counter int
	pool    []server
}

func (w *WorkerPool) inc() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.counter == len(w.pool)-1 {
		w.counter = 0
	} else {
		fmt.Printf("HELLO\n")
		w.counter += 1
	}
}

func heartBeat(ticker *time.Ticker, workers *WorkerPool) {
	for {
		// Now send a heartbeat signal to all servers
		// Then based on the response returned edit the alive values
		for id, server := range workers.pool {
			resp, err := http.Get(server.address + "/heartBeat")
			if err != nil {
				workers.pool[id].alive = false
				continue
			}
			fmt.Println(resp.StatusCode)
			workers.pool[id].alive = true
			fmt.Println("Alive: %v", workers.pool[id].address)
		}

		tm := <-ticker.C
		fmt.Println(tm)
	}
}

func nextUp(workers *WorkerPool) *url.URL {
	for range workers.pool {
		fmt.Printf("%v", workers.counter)
		if workers.pool[workers.counter].alive == true {
			break
		}
		workers.inc()
	}
	worker := workers.pool[workers.counter]
	fmt.Printf("Sent to: %v", worker.address)
	beUrl, err := url.Parse(worker.address)
	if err != nil {
		log.Fatal(err)
	}
	return beUrl
}

func main() {
	worker := WorkerPool{pool: []server{{address: "http://localhost:1025", alive: false},
		{address: "http://localhost:1026", alive: false},
		{address: "http://localhost:1027", alive: false}}}

	tick := time.NewTicker(10 * time.Second)
	go heartBeat(tick, &worker)

	http.ListenAndServe(":8090", &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetXForwarded()
			r.SetURL(nextUp(&worker))
			worker.inc()
		},
	})

}
