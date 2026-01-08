package routes

import (
	"github.com/gorilla/mux"
	"golang-todo-api/controllers"
)

func SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/todos", controllers.CreateTodo).Methods("POST")
	r.HandleFunc("/todos", controllers.GetTodos).Methods("GET")
	r.HandleFunc("/todos/{id}", controllers.GetTodoByID).Methods("GET")
	r.HandleFunc("/todos/{id}", controllers.UpdateTodo).Methods("PUT")
	r.HandleFunc("/todos/{id}", controllers.DeleteTodo).Methods("DELETE")

	return r
}