package routes

import (
    "database/sql"
    "net/http"
    
    "belize-holidays-api/handlers"
    
    "github.com/gorilla/mux"
)

func SetupRoutes(r *mux.Router, db *sql.DB) {
    // Set database connection in handlers
    handlers.SetDB(db)
    
    // API routes
    r.HandleFunc("/api/holidays/current-month", handlers.GetCurrentMonthHolidays).Methods("GET", "OPTIONS")
    r.HandleFunc("/api/holidays/year/{year}/occasions", handlers.GetAllOccasionsForYear).Methods("GET", "OPTIONS")
    r.HandleFunc("/api/holidays/year/{year}/dates", handlers.GetAllDatesForYear).Methods("GET", "OPTIONS")
    r.HandleFunc("/api/holidays/year/{year}/days", handlers.GetAllDaysForYear).Methods("GET", "OPTIONS")
    r.HandleFunc("/api/holidays/is-holiday", handlers.IsTodayHoliday).Methods("GET", "OPTIONS")
    r.HandleFunc("/api/holidays/next-holiday", handlers.GetNextHoliday).Methods("GET", "OPTIONS")
    r.HandleFunc("/api/holidays/this-month", handlers.GetThisMonthHolidays).Methods("GET", "OPTIONS")
    r.HandleFunc("/api/holidays/next-month", handlers.GetNextMonthHolidays).Methods("GET", "OPTIONS")
    r.HandleFunc("/api/holidays/year/{year}", handlers.GetHolidaysForSpecificYear).Methods("GET", "OPTIONS")
    
    // Serve static files (UI)
    r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static")))
}