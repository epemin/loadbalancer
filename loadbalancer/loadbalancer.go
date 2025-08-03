package main

import (
	"io"
	"log"
	"net/http"
	"sync/atomic"
)

var backends = []string{
	"http://red:9001",
	"http://yellow:9002",
	"http://green:9003",
}

var counter uint64

func main() {
	http.HandleFunc("/", handleRequest)
	log.Println("Load balancer 8080 portunda çalışıyor...")
	http.ListenAndServe(":8080", nil)
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	index := atomic.AddUint64(&counter, 1)
	backend := backends[index%uint64(len(backends))]

	url := backend + r.RequestURI

	resp, err := http.Get(url)
	if err != nil {
		http.Error(w, "Backend'e ulaşılmadı: "+err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer resp.Body.Close()

	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}
