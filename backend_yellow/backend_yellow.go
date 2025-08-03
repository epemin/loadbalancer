package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "<h1 style='color:gold;'>SARI</h1>")
	})

	fmt.Println("SARI sunucu 9002 potunu dinliyor...")
	http.ListenAndServe(":9002", nil)
}
