package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"golang-todo-api/models"
	"golang-todo-api/utils"
)

var todos []models.Todo
var idCounter = 1

// CREATE
func CreateTodo(w http.ResponseWriter, r *http.Request) {
	var todo models.Todo
	json.NewDecoder(r.Body).Decode(&todo)

	todo.ID = idCounter
	todo.Status = "pending"
	todo.CreatedAt = time.Now()

	idCounter++
	todos = append(todos, todo)

	utils.JsonResponse(w, http.StatusCreated, todo)
}

// GET ALL
func GetTodos(w http.ResponseWriter, r *http.Request) {
	utils.JsonResponse(w, http.StatusOK, todos)
}

// GET DETAIL
func GetTodoByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	for _, todo := range todos {
		if todo.ID == id {
			utils.JsonResponse(w, http.StatusOK, todo)
			return
		}
	}
	utils.JsonResponse(w, http.StatusNotFound, map[string]string{
		"message": "Todo not found",
	})
}

// UPDATE
func UpdateTodo(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	for i, todo := range todos {
		if todo.ID == id {
			json.NewDecoder(r.Body).Decode(&todos[i])
			todos[i].ID = id
			todos[i].CreatedAt = todo.CreatedAt

			utils.JsonResponse(w, http.StatusOK, todos[i])
			return
		}
	}
	utils.JsonResponse(w, http.StatusNotFound, map[string]string{
		"message": "Todo not found",
	})
}

// DELETE
func DeleteTodo(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	for i, todo := range todos {
		if todo.ID == id {
			todos = append(todos[:i], todos[i+1:]...)
			utils.JsonResponse(w, http.StatusOK, map[string]string{
				"message": "Todo deleted",
			})
			return
		}
	}
	utils.JsonResponse(w, http.StatusNotFound, map[string]string{
		"message": "Todo not found",
	})
}
