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
		l := log.New(os.Stdout, "[Server3] ", log.Ldate|log.Ltime)
		l.Printf("running...")
		io.WriteString(w, "Hello World 3\n")
	}
	http.HandleFunc("/", homeHandler)
	fmt.Println("Starting server 3 at port 8083")
	log.Fatal(http.ListenAndServe(":8083", nil))
}
