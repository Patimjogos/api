package main

import (
	"net/http"
)

func main() {

	db := InitDB()

	/// http

	http.HandleFunc("/get", GetTasks(db))

	http.HandleFunc("/create", CreateTask(db))
	http.HandleFunc("/delete", DeleteTask(db))
	http.HandleFunc("/update", UpdateTask(db))

	http.ListenAndServe(":8080", nil)

}
