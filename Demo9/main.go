package main

import (
	"fmt"
	"httpdemo/controllers"
	"io"
	"net/http"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("In Recover ", r)
		}
	}()
	h1 := func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, "<h1>Index Page -> /emps is exposed </h1>")
	}
	http.HandleFunc("/", h1)
	http.HandleFunc("/emps", controllers.Processemps)
	fmt.Println("Starting Server on 8080")
	err := http.ListenAndServe(":8080", nil)
	fmt.Println("Error starting server ", err)
}
