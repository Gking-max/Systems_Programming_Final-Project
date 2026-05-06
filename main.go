package main

import (
    "database/sql"
    "log"
    "net/http"
    
    "belize-holidays-api/routes"
    
    _ "github.com/lib/pq"
    "github.com/gorilla/mux"
)

var db *sql.DB

func main() {
    // PostgreSQL connection string - changed to student_event_tracker
    connStr := "postgres://postgres:postgres@db:5432/student_event_tracker?sslmode=disable"
    
    var err error
    db, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal("Error connecting to database:", err)
    }
    defer db.Close()
    
    if err = db.Ping(); err != nil {
        log.Fatal("Database ping failed:", err)
    }
    
    log.Println("✅ Database connected successfully")
    
    // Create router
    r := mux.NewRouter()
    
    // Setup routes
    routes.SetupRoutes(r, db)
    
    // Start server
    log.Println("🚀 Server starting on http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}