package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
)

type WorkerPool struct {
	mu      sync.Mutex
	counter int
	pool    []string
}

func (w *WorkerPool) inc() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.counter == len(w.pool) {
		w.counter = 0
	} else {
		w.counter += 1
	}
}

func nextUp(port string) *url.URL {
	address := fmt.Sprintf("http://localhost:%v", port)
	beUrl, err := url.Parse(address)
	if err != nil {
		log.Fatal(err)
	}
	return beUrl
}

func main() {
	worker := WorkerPool{pool: []string{"1025", "1026", "1027"}}
	http.ListenAndServe(":8090", &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetXForwarded()
			r.SetURL(nextUp(worker.pool[worker.counter]))
			worker.inc()
		},
	})

}
