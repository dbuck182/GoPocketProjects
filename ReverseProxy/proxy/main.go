package main

import (
	"fmt"
	"log"
	"net"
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
	mu      sync.RWMutex
	counter int
	pool    []server
}

type RateLimiter struct {
	mu       sync.Mutex
	requests map[string]int
}

const MAX_REQUESTS_PER_MINUTE = 5

func (w *WorkerPool) inc() {
	if w.counter == len(w.pool)-1 {
		w.counter = 0
	} else {
		w.counter += 1
	}
}

func (rl *RateLimiter) ResetRateLimiter(ticker *time.Ticker) {
	for {
		tm := <-ticker.C
		rl.mu.Lock()
		clear(rl.requests)
		fmt.Printf("Reset RateLimiter: %v", tm)
		rl.mu.Unlock()
	}
}

func heartBeat(ticker *time.Ticker, workers *WorkerPool) {
	for {
		// Now send a heartbeat signal to all servers
		// Then based on the response returned edit the alive values
		for id, server := range workers.pool {
			resp, err := http.Get(server.address + "/heartBeat")
			if err != nil || resp.StatusCode != 200 {
				workers.pool[id].alive = false
				continue
			}
			workers.pool[id].alive = true
			fmt.Printf("Alive: %v\n", workers.pool[id].address)
		}

		tm := <-ticker.C
		fmt.Printf("Heartbeat Sent: %v\n", tm)
	}
}

func nextUp(workers *WorkerPool) *url.URL {
	workers.mu.Lock()
	for range workers.pool {
		fmt.Printf("%v", workers.counter)
		if workers.pool[workers.counter].alive == true {
			break
		}
		workers.inc()
	}
	worker := workers.pool[workers.counter]
	fmt.Printf("Sent to: %v\n", worker.address)
	beUrl, err := url.Parse(worker.address)
	if err != nil {
		log.Fatal(err)
	}
	workers.mu.Unlock()
	return beUrl
}

func rateLimit(rateLimiter *RateLimiter, handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			fmt.Println("Error with ip")
		}
		rateLimiter.mu.Lock()
		rateLimiter.requests[ip] += 1
		fmt.Printf("ip:%v count: %v\n", ip, rateLimiter.requests[ip])
		if rateLimiter.requests[ip] > MAX_REQUESTS_PER_MINUTE {
			fmt.Fprintln(w, "You are ratelimited! try again in a minute.")
		} else {
			handler.ServeHTTP(w, r)
		}
		rateLimiter.mu.Unlock()
	})
}

func main() {
	worker := WorkerPool{pool: []server{{address: "http://localhost:1025", alive: false},
		{address: "http://localhost:1026", alive: false},
		{address: "http://localhost:1027", alive: false}}}

	tick := time.NewTicker(10 * time.Second)
	go heartBeat(tick, &worker)
	// Need to write some middleware in order to track the current ip addresses connected
	// Then I can rate limit when needed
	rate_limit_ticker := time.NewTicker(60 * time.Second)
	r_request_limiter := RateLimiter{requests: make(map[string]int)}
	go r_request_limiter.ResetRateLimiter(rate_limit_ticker)

	var handler http.Handler = &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetXForwarded()
			r.SetURL(nextUp(&worker))
			worker.mu.Lock()
			worker.inc()
			worker.mu.Unlock()
		},
	}

	http.ListenAndServe(":8090", rateLimit(&r_request_limiter, handler))

}
