package main

import (
	"fmt"
	"net/http"
	"httpdemo/controllers"
	"io"
)

func main(){
	h1 := func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, "<h1>Index Page -> /emps is exposed </h1>")
	}
	h2 := controllers.Processemps

	http.HandleFunc("/", h1)
	http.HandleFunc("/emps", h2)
	fmt.Println("Starting Server on 8080")
	err := http.ListenAndServe(":8080", nil)
	fmt.Println("Error starting server ", err)
}