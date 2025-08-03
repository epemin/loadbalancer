package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "<h1 style='color:red;'>KIRMIZI</h1>")
	})

	fmt.Println("KIRMIZI sunucu 9001 potunu dinliyor...")
	http.ListenAndServe(":9001", nil)
}
