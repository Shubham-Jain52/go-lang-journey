package main

import (
	"fmt"
	"log"
	"net/http"	
)

func formHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/form" {
		http.Error(w, "404 not found", http.StatusNotFound)
		return
	}
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		fmt.Fprintf(w, "ParseForm() err: %v", err)
		return
	}
	fmt.Fprintf(w, "Post request successful\n")
	Name := r.FormValue("Name")
	Address := r.FormValue("Address")
	fmt.Fprintf(w, "Name = %s\n", Name)
	fmt.Fprintf(w, "Address = %s\n", Address)
	fmt.Fprintf(w, "Form submitted successfully!\n")
}



func helloHandler(w http.ResponseWriter, r *http.Request) {
if r.URL.Path != "/hello" {
	http.Error(w, "404 not found", http.StatusNotFound)
	return
}
if r.Method != "GET" {
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	return	
}
fmt.Fprintf(w, "Hola!")


}


func main(){

	fileserver := http.FileServer((http.Dir("./static")))
	http.Handle("/", fileserver)
	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/form", formHandler)
	fmt.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}