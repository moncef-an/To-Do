package handler

import (
    "encoding/json"
    "net/http"
    "strconv"
    "github.com/gorilla/mux"
    "github.com/moncef-an/to-do/internal/models"
    "github.com/moncef-an/to-do/internal/service"
)

type TodoHandler struct {
    service *service.TodoService
}

func NewTodoHandler(s *service.TodoService) *TodoHandler {
    return &TodoHandler{service: s}
}

func (h *TodoHandler) GetTodos(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	todos, err := h.service.GetUserTodos(userID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todos)
}
func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
    var todo models.Todo
    if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
        http.Error(w, "invalide data", http.StatusBadRequest)
        return
    }
    if err := h.service.CreateTodo(&todo); err != nil {
        http.Error(w, err.Error(), http.StatusUnprocessableEntity)
        return
    }
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(map[string]string{"message": "Create is done"})
}
func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
    params := mux.Vars(r)
    id, _ := strconv.ParseUint(params["id"], 10, 32)
    userID := r.Header.Get("X-User-ID")

    if err := h.service.DeleteTodo(uint(id), userID); err != nil {
        http.Error(w, err.Error(), http.StatusForbidden)
        return
    }

    w.WriteHeader(http.StatusNoContent)
}
func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
    params := mux.Vars(r)
    id, err := strconv.ParseUint(params["id"], 10, 32)
    if err != nil {
        http.Error(w, "Non-real important identifier", http.StatusBadRequest)
        return
    }
    var updatedTodo models.Todo
    if err := json.NewDecoder(r.Body).Decode(&updatedTodo); err != nil {
        http.Error(w, "json data bad", http.StatusBadRequest)
        return
    }
    userID := r.Header.Get("X-User-ID")

    if err := h.service.UpdateTask(uint(id), userID, &updatedTodo); err != nil {
        http.Error(w, err.Error(), http.StatusForbidden)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "message": "update success",
    })
}