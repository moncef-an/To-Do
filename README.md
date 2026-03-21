# 📝 To-Do API (Golang + MySQL)

A simple RESTful API built with **Go (Golang)** and **Gorilla Mux** to manage tasks (To-Do list). This project demonstrates backend fundamentals such as routing, CRUD operations, MySQL integration, and repository pattern.

---

## 🚀 Features

* Create a task
* Get all tasks
* Get task by ID
* Update a task
* Delete a task
* Filter tasks by user

---

## 🛠️ Tech Stack

* **Language:** Go (Golang)
* **Router:** Gorilla Mux
* **Architecture:** Handler / Repository pattern
* **Database:** MySQL
* **ORM:** GORM

---

## 📁 Project Structure


.
├── internal/
│ ├── handlers/ # HTTP handlers
│ ├── models/ # Data models
│ ├── repository/ # Database logic
├── routes/ # Route definitions
├── database/ # MySQL connection
├── main.go # Entry point


---

## ▶️ Get Started

### 1. Clone the repository

bash
git clone https://github.com/moncef-an/To-Do.git
cd To-Do
### 2. Install dependencies
go mod tidy
### 3. Configure MySQL

Create a database (example: tododb)

Update your DSN in database.Connect():

user:password@tcp(localhost:3306)/tododb?charset=utf8&parseTime=True&loc=Local

Example in Go:

dsn := "root:password@tcp(localhost:3306)/tododb?charset=utf8&parseTime=True&loc=Local"
db, err := database.Connect(dsn)
if err != nil {
    log.Fatal(err)
}
### 4. Run the server
go run main.go

The server will start and listen for API requests.

## 🌐 API Endpoints
Method	Endpoint	Description
GET	/tasks	Get all tasks
GET	/tasks/{id}	Get task by ID
POST	/tasks	Create a task
PUT	/tasks/{id}	Update a task
DELETE	/tasks/{id}	Delete a task
GET	/tasks/user/{userId}	Get tasks by user
## 📌 Example Request

Create Task:

{
  "title": "Learn Go",
  "completed": false,
  "user_id": 1
}
## ⚠️ Limitations

No authentication yet

Basic error handling

Pagination not implemented

## 🔮 Future Improvements

Add JWT authentication

Add input validation

Implement pagination & filtering

Upgrade to GORM v2 if needed

Dockerize the application

## 👨‍💻 Author

Moncef Aouina
GitHub: https://github.com/moncef-an

## ⭐ Notes

This project is part of my journey to becoming a backend developer. Feedback and suggestions are welcome!
