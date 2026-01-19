package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func main() {
	homeHandler := func(w http.ResponseWriter, req *http.Request) {
		l := log.New(os.Stdout, "[Server1] ", log.Ldate|log.Ltime)
		l.Printf("running...")
		io.WriteString(w, "Hello World\n")
	}
	http.HandleFunc("/", homeHandler)
	fmt.Println("Starting server 1 at port 8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
