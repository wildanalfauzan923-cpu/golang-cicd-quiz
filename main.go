package main

import (
	"fmt"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Halo dari aplikasi Golang CI/CD!")
}

func main() {
	http.HandleFunc("/", helloHandler)
	fmt.Println("Server berjalan di :8080")
	_ = http.ListenAndServe(":8080", nil)
}
