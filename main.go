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
	newHabit.StartDate = time.Now()
	habits = append(habits, newHabit)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newHabit)
}

func getHabitByIdHandler(w http.ResponseWriter, r *http.Request) {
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

func updateHabitHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	vars := mux.Vars(r)
	id := vars["id"]

	for i := range habits {
		if habits[i].Id == id {
			var updatedHabit Habit
			err := json.NewDecoder(r.Body).Decode(&updatedHabit)
			if err != nil {
				http.Error(w, "Invalid input", http.StatusBadRequest)
				return
			}
			if updatedHabit.Name != "" {
				habits[i].Name = updatedHabit.Name
			}
			if updatedHabit.Description != "" {
				habits[i].Description = updatedHabit.Description
			}
			if updatedHabit.Frequency != "" {
				habits[i].Frequency = updatedHabit.Frequency
			}

			json.NewEncoder(w).Encode(habits[i])
			return
		}
	}
	http.Error(w, "Habit not found", http.StatusNotFound)
}

func deleteHabitHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	for i, habit := range habits {
		if habit.Id == id {
			habits = append(habits[:i], habits[i+1:]...)

			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Habit not found", http.StatusNotFound)
}

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/", homeHandler).Methods("GET")
	r.HandleFunc("/habits", getHabitsHandler).Methods("GET")
	r.HandleFunc("/habits", createHabitHandler).Methods("POST")
	r.HandleFunc("/habits/{id}", getHabitByIdHandler).Methods("GET")
	r.HandleFunc("/habits/{id}", updateHabitHandler).Methods("PATCH")
	r.HandleFunc("/habits/{id}", deleteHabitHandler).Methods("DELETE")

	fmt.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", r)
}
