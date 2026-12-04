package controllers

import (
	"net/http"
	"io"
	"fmt"
	"httpdemo/types"
	"httpdemo/storage"
)

func Processemps(w http.ResponseWriter, r *http.Request) {
	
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
		empdao := storage.EmpDao{str}
		body, err := io.ReadAll(r.Body)
		emp, err1 := types.FromEmpjson(string(body))
		if err != nil || err1 != nil {
			fmt.Println("Error parsing JSON", err)
			w.WriteHeader(http.StatusBadRequest)
		}
		fmt.Println("Emp processed ", emp)		
		err = empdao.Insert(emp)		
		if err != nil {
			w.WriteHeader(http.StatusConflict)		
			}	else {
			w.WriteHeader(http.StatusCreated)		
		}

}