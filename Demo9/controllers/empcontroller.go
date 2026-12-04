package controllers

import (
	"net/http"
	"io"
	"fmt"
	"httpdemo/types"
)

func Processemps(w http.ResponseWriter, r *http.Request) {
	io.WriteString(w, "<h1>emps </h1>")
	switch r.Method{
		case http.MethodGet:
			io.WriteString(w, "GET  Function  #2!\n")
		case http.MethodPost:
			postprocess(w, r)
		case http.MethodPut:
			io.WriteString(w, "PUT  Function  #2!\n")
		case http.MethodDelete:
			io.WriteString(w, "delete  Function  #2!\n")
		default:
			io.WriteString(w, "Methodnot allowed  Function  #2!\n")		
		}
	}


func postprocess(w http.ResponseWriter, r *http.Request){
		body, err := io.ReadAll(r.Body)
		if err != nil {
			fmt.Println("Error reading request body", err)
			return
		}
		io.WriteString(w, "<p>POST method</p>")
		fmt.Println(string(body))
		emp, err := types.FromEmpjson(string(body))
		if err != nil {
			fmt.Println("Error parsing JSON", err)
			return
		}
		io.WriteString(w, "<p>Employee data processed</p>")
		io.WriteString(w, "<p>Employee ID: "+fmt.Sprint(emp.Empno)+"</p>")
		io.WriteString(w, "<p>Name: "+emp.Ename+"</p>")
		io.WriteString(w, "<p>Salary: "+fmt.Sprint(emp.Salary)+"</p>")
}