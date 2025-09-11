package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type Habit struct {
	Id          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"desciption"`
	Frequency   string    `json:"frequency"`
	StartDate   time.Time `json:"startDate"`
}

type Entry struct {
	Id        string    `json:"id"`
	HabitId   string    `json:"habitId"`
	TimeStamp time.Time `json:"timestamp"`
	Note      string    `json:"note"`
}

var habits = []Habit{
	{Id: uuid.New().String(), Name: "Exercise", Description: "2h of exercise", Frequency: "Weekly", StartDate: time.Now()},
}
var entries []Entry

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, welcome to Habit Tracker!")
}

func getHabitsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(habits)
}

func createHabitHandler(w http.ResponseWriter, r *http.Request) {
	var newHabit Habit

	err := json.NewDecoder(r.Body).Decode(&newHabit)
	if err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	newHabit.Id = uuid.New().String()
	habits = append(habits, newHabit)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newHabit)
}

func getHabitById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	vars := mux.Vars(r)
	id := vars["id"]

	for _, habit := range habits {
		if habit.Id == id {
			json.NewEncoder(w).Encode(habit)
			return
		}
	}

	http.Error(w, "Habit not found", http.StatusNotFound)
}

func habitsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		getHabitsHandler(w, r)
	} else if r.Method == http.MethodPost {
		createHabitHandler(w, r)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/habits", habitsHandler)

	fmt.Println("Server running at http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
