package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "<h1 style='color:green;'>YEŞİL</h1>")
	})

	fmt.Println("YEŞİL sunucu 9003 potunu dinliyor...")
	http.ListenAndServe(":9003", nil)
}
