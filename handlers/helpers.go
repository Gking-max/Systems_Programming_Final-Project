package handlers

import (
    "encoding/json"
    "net/http"
    "time"
)

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func getCurrentMonth() string {
    return time.Now().Format("January")
}

func getCurrentYear() int {
    return time.Now().Year()
}

func getMonthNumber(monthName string) int {
    months := map[string]int{
        "January": 1, "February": 2, "March": 3, "April": 4,
        "May": 5, "June": 6, "July": 7, "August": 8,
        "September": 9, "October": 10, "November": 11, "December": 12,
    }
    return months[monthName]
}

func getNextMonth(currentMonth string) string {
    months := []string{"January", "February", "March", "April", "May", "June", 
                       "July", "August", "September", "October", "November", "December"}
    
    currentIndex := getMonthNumber(currentMonth) - 1
    nextIndex := (currentIndex + 1) % 12
    return months[nextIndex]
}