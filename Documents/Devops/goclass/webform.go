package main

import (
	"fmt"
	"net/http"
	"os"
)

func handler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Path[1:]
	color := os.Getenv("BG_COLOR")
	if color == "" {
		color = "green" //default color if not specified
	}
	fmt.Fprintf(w, "<body style='background-color:%s'><h1>Hello, %s!</h1></body>", color, name)

}

func main() {
	http.HandleFunc("/", handler)
	http.ListenAndServe(":8080", nil)
}
