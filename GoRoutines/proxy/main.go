package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

func nextUp() *url.URL {
	beUrl, err := url.Parse("http://localhost:1025")
	if err != nil {
		log.Fatal(err)
	}
	return beUrl
}

func main() {

	// servers := [...]int{1025, 1026, 1027}
	http.ListenAndServe(":8090", &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetXForwarded()
			r.SetURL(nextUp())

		},
	})

}
