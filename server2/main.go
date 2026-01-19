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
		l := log.New(os.Stdout, "[Server2] ", log.Ldate|log.Ltime)
		l.Printf("running...")
		io.WriteString(w, "Hello World 2\n")
	}
	http.HandleFunc("/", homeHandler)
	fmt.Println("Starting server 2 at port 8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}
