package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// esto es el modelo de de la Tarea
type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Complete  bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

// Almacenamiento en memoria

var (
	tasks     = make(map[int]Task)
	nextID    = 1
	taskMutex sync.RWMutex
)

// un handler para la raiz

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	response := map[string]string{
		"message":   "Bienvenidos a esta Api de Tareas",
		"version":   "1.0",
		"endpoints": "GET /tasks - Listar todas las tareas, GET /tasks/{id} - Obtener una tarea especifica, POST /tasks - Crear una nueva tarea, PUT /tasks/{id} - Actualizar tarea, DELETE /tasks/{id} - Eliminar tarea",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GET/tasks en listar todas las tareas

func getTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	taskMutex.RLock()
	tasksList := make([]Task, 0, len(tasks))
	for _, task := range tasks {
		tasksList = append(tasksList, task)
	}
	taskMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasksList)
}

// GET /tasks/{id} - Obtener tarea específica
func getTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Extraer ID de la URL
	idStr := r.URL.Path[len("/tasks/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	taskMutex.RLock()
	task, exists := tasks[id]
	taskMutex.RUnlock()

	if !exists {
		http.Error(w, "Tarea no encontrada", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

// POST /tasks - Crear nueva tarea
func createTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var newTask Task
	if err := json.NewDecoder(r.Body).Decode(&newTask); err != nil {
		http.Error(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	// Validación básica
	if newTask.Title == "" {
		http.Error(w, "El título es obligatorio", http.StatusBadRequest)
		return
	}

	taskMutex.Lock()
	newTask.ID = nextID
	newTask.CreatedAt = time.Now()
	tasks[nextID] = newTask
	nextID++
	taskMutex.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newTask)
}

// PUT /tasks/{id} - Actualizar tarea
func updateTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Extraer ID
	idStr := r.URL.Path[len("/tasks/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var updatedTask Task
	if err := json.NewDecoder(r.Body).Decode(&updatedTask); err != nil {
		http.Error(w, "Datos inválidos", http.StatusBadRequest)
		return
	}

	taskMutex.Lock()
	defer taskMutex.Unlock()

	task, exists := tasks[id]
	if !exists {
		http.Error(w, "Tarea no encontrada", http.StatusNotFound)
		return
	}

	// Actualizar campos
	if updatedTask.Title != "" {
		task.Title = updatedTask.Title
	}
	task.Complete = updatedTask.Complete

	tasks[id] = task

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

// DELETE /tasks/{id} - Eliminar tarea
func deleteTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	// Extraer ID
	idStr := r.URL.Path[len("/tasks/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	taskMutex.Lock()
	defer taskMutex.Unlock()

	if _, exists := tasks[id]; !exists {
		http.Error(w, "Tarea no encontrada", http.StatusNotFound)
		return
	}

	delete(tasks, id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Tarea eliminada exitosamente",
	})
}

// Manejador principal para /tasks
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/tasks":
		switch r.Method {
		case http.MethodGet:
			getTasks(w, r)
		case http.MethodPost:
			createTask(w, r)
		default:
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	case len(r.URL.Path) > len("/tasks/") && r.URL.Path[:len("/tasks/")] == "/tasks/":
		switch r.Method {
		case http.MethodGet:
			getTask(w, r)
		case http.MethodPut:
			updateTask(w, r)
		case http.MethodDelete:
			deleteTask(w, r)
		default:
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		}
	default:
		http.NotFound(w, r)
	}
}

func main() {
	// Configurar rutas
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/tasks", tasksHandler)
	http.HandleFunc("/tasks/", tasksHandler)

	// Configurar servidor
	port := ":8080"
	log.Printf("Servidor API iniciado en http://localhost%s", port)
	log.Printf("Prueba los endpoints con curl o Postman")

	// Iniciar algunas tareas de ejemplo
	taskMutex.Lock()
	tasks[1] = Task{ID: 1, Title: "Aprender Go", Complete: true, CreatedAt: time.Now()}
	tasks[2] = Task{ID: 2, Title: "Crear una API REST", Complete: false, CreatedAt: time.Now()}
	nextID = 3
	taskMutex.Unlock()

	// Iniciar servidor
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Error al iniciar servidor:", err)
	}
}
