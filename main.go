package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	_ "github.com/mattn/go-sqlite3"
)

type User struct {
	ID   int
	Name string
	Age  int
}

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./users.db")
	if err != nil {
		panic(err)
	}

	createTableSQL := `CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		age INTEGER NOT NULL
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		panic(err)
	}

	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)

	if count == 0 {
		_, err = db.Exec("INSERT INTO users (name, age) VALUES (?, ?), (?, ?)",
			"Анна", 25, "Джавохир", 20)
		if err != nil {
			panic(err)
		}
		fmt.Println("Добавлены начальные данные в базу")
	}
}

func findUserByID(id int) (User, error) {
	var user User
	query := "SELECT id, name, age FROM users WHERE id = ?"
	err := db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Age)
	return user, err
}

func getAllUsers() ([]User, error) {
	rows, err := db.Query("SELECT id, name, age FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.Name, &user.Age)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello JK")
}

func getUsersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Используй GET метод", http.StatusMethodNotAllowed)
		return
	}

	users, err := getAllUsers()
	if err != nil {
		http.Error(w, "Ошибка получения данных", http.StatusInternalServerError)
		return
	}

	fmt.Fprintln(w, "Список пользователей:")
	for _, user := range users {
		fmt.Fprintf(w, "ID: %d, Имя: %s, Возраст: %d\n", user.ID, user.Name, user.Age)
	}
}

func postUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Используй POST метод", http.StatusMethodNotAllowed)
		return
	}

	name := r.URL.Query().Get("name")
	ageStr := r.URL.Query().Get("age")

	if name == "" || ageStr == "" {
		http.Error(w, "Укажи name и age", http.StatusBadRequest)
		return
	}

	age, err := strconv.Atoi(ageStr)
	if err != nil {
		http.Error(w, "Age должно быть числом", http.StatusBadRequest)
		return
	}

	result, err := db.Exec("INSERT INTO users (name, age) VALUES (?, ?)", name, age)
	if err != nil {
		http.Error(w, "Ошибка сохранения", http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	fmt.Fprintf(w, "Пользователь добавлен с ID: %d", id)
}

func putUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Используй PUT метод", http.StatusMethodNotAllowed)
		return
	}

	var id int
	fmt.Sscanf(r.URL.Path, "/user/%d", &id)

	_, err := findUserByID(id)
	if err != nil {
		http.Error(w, "Пользователь не найден", http.StatusNotFound)
		return
	}

	name := r.URL.Query().Get("name")
	ageStr := r.URL.Query().Get("age")

	if name == "" || ageStr == "" {
		http.Error(w, "Укажи name и age", http.StatusBadRequest)
		return
	}

	age, err := strconv.Atoi(ageStr)
	if err != nil {
		http.Error(w, "Age должно быть числом", http.StatusBadRequest)
		return
	}

	_, err = db.Exec("UPDATE users SET name = ?, age = ? WHERE id = ?", name, age, id)
	if err != nil {
		http.Error(w, "Ошибка обновления", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "Пользователь с ID %d обновлен", id)
}

func deleteUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Используй DELETE метод", http.StatusMethodNotAllowed)
		return
	}

	var id int
	fmt.Sscanf(r.URL.Path, "/user/%d", &id)

	_, err := findUserByID(id)
	if err != nil {
		http.Error(w, "Пользователь не найден", http.StatusNotFound)
		return
	}

	_, err = db.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		http.Error(w, "Ошибка удаления", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "Пользователь с ID %d удален", id)
}

func main() {
	initDB()
	defer db.Close()

	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/users", getUsersHandler)
	http.HandleFunc("/user", postUserHandler)
	http.HandleFunc("/user/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			putUserHandler(w, r)
		case http.MethodDelete:
			deleteUserHandler(w, r)
		default:
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Сервер запущен на localhost:5050")
	fmt.Println("Доступные команды:")
	fmt.Println("  GET    /users                    - показать всех пользователей")
	fmt.Println("  POST   /user?name=Имя&age=20     - добавить пользователя")
	fmt.Println("  PUT    /user/1?name=Новое&age=25 - обновить пользователя с ID=1")
	fmt.Println("  DELETE /user/1                   - удалить пользователя с ID=1")
	http.ListenAndServe("localhost:5050", nil)
}
