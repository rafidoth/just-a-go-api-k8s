package main

import (
	"fmt"
	"net/http"
)

func main(){


	mux := http.NewServeMux()
	just_a_route := "/api/v1/just_a_route"
	mux.HandleFunc(fmt.Sprintf("GET %v", just_a_route), justSendReply)

	fmt.Printf("Starting server \n")
	http.ListenAndServe(":4321", mux)



}

func justSendReply(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Just A Http Response, nothing serious") )
}
