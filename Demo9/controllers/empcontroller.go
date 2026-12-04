package controllers

import (
	"net/http"
	"io"
)

func Processemps(w http.ResponseWriter, _ *http.Request) {
	io.WriteString(w, "<h1>emps </h1>")
	}