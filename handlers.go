package main

import (
	"encoding/json"
	"net/http"

	"gorm.io/gorm"
)

func GetTasks(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var tasks []Task
		result := db.Find(&tasks)
		if result.Error != nil {
			http.Error(w, "Erro ao buscar registros no banco de dados.", http.StatusBadRequest)
		}
		w.Header().Set("Content-Type", "Application/json")
		json.NewEncoder(w).Encode(&tasks)
	}
}

func CreateTask(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		param := r.URL.Query()
		info := param.Get("Info")
		newTask := Task{Info: info}
		result := db.Create(&newTask)
		if result.Error != nil {
			http.Error(w, "Erro ao criar task", http.StatusConflict)
		}
		w.Header().Set("Content-Type", "Application/json")
		msg := map[string]string{"Status": "Create", "Value": "Task Criada."}
		json.NewEncoder(w).Encode(&msg)

	}
}

func DeleteTask(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		param := r.URL.Query()
		id := param.Get("ID")
		result := db.Delete(&Task{}, id)
		if result.Error != nil {
			http.Error(w, "Erro ao procurar id", http.StatusNotFound)
		}
		msg := map[string]string{"Status": "Deletado", "Value": "Deletado."}
		w.Header().Set("Content-Type", "Application/json")
		json.NewEncoder(w).Encode(msg)
	}

}

func UpdateTask(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		param := r.URL.Query()
		ID := param.Get("ID")
		Info := param.Get("Info")
		result := db.Model(&Task{}).Where("ID = ?", ID).Update("Info", Info)
		if result.Error != nil {
			http.Error(w, "Erro ao buscar id", http.StatusNotFound)
		}
		msg := map[string]string{"Status": "Update", "Value": "Update."}
		w.Header().Set("Content-Type", "Application/json")
		json.NewEncoder(w).Encode(msg)

	}

}
