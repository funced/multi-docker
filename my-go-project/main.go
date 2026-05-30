package main

import (
	"fmt"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "<h1>hello! you have succesfully containerise your go app </h1>")
}

func main() {
	http.HandleFunc("/", helloHandler)
	fmt.Println("server is running in port 8080")
	http.ListenAndServe(":8080", nil)
}
