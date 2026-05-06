package handlers

import (
    "database/sql"
    "net/http"
    "strconv"
    "time"
    
    "github.com/gorilla/mux"
)

var db *sql.DB

func SetDB(database *sql.DB) {
    db = database
}

// 1. Get holidays in the current month
func GetCurrentMonthHolidays(w http.ResponseWriter, r *http.Request) {
    currentMonth := getCurrentMonth()
    currentYear := getCurrentYear()
    
    query := `SELECT day, date, occasion FROM holidays 
              WHERE year = $1 AND LOWER(date) LIKE $2 
              ORDER BY date`
    
    rows, err := db.Query(query, currentYear, "%"+currentMonth+"%")
    if err != nil {
        writeJSON(w, 500, map[string]string{"error": err.Error()})
        return
    }
    defer rows.Close()
    
    var holidays []HolidayResponse
    for rows.Next() {
        var h HolidayResponse
        rows.Scan(&h.Day, &h.Date, &h.Occasion)
        holidays = append(holidays, h)
    }
    
    writeJSON(w, 200, holidays)
}

// 2. Get all occasions for a specific year
func GetAllOccasionsForYear(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    year, err := strconv.Atoi(vars["year"])
    if err != nil {
        writeJSON(w, 400, map[string]string{"error": "Invalid year format"})
        return
    }
    
    if year != 2026 {
        writeJSON(w, 400, map[string]string{"error": "Only 2026 holidays are available"})
        return
    }
    
    query := `SELECT occasion FROM holidays WHERE year = $1 ORDER BY date`
    rows, err := db.Query(query, year)
    if err != nil {
        writeJSON(w, 500, map[string]string{"error": err.Error()})
        return
    }
    defer rows.Close()
    
    var occasions []string
    for rows.Next() {
        var occasion string
        rows.Scan(&occasion)
        occasions = append(occasions, occasion)
    }
    
    writeJSON(w, 200, occasions)
}

// 3. Get all dates for a specific year
func GetAllDatesForYear(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    year, err := strconv.Atoi(vars["year"])
    if err != nil {
        writeJSON(w, 400, map[string]string{"error": "Invalid year format"})
        return
    }
    
    if year != 2026 {
        writeJSON(w, 400, map[string]string{"error": "Only 2026 holidays are available"})
        return
    }
    
    query := `SELECT date FROM holidays WHERE year = $1 ORDER BY date`
    rows, err := db.Query(query, year)
    if err != nil {
        writeJSON(w, 500, map[string]string{"error": err.Error()})
        return
    }
    defer rows.Close()
    
    var dates []string
    for rows.Next() {
        var date string
        rows.Scan(&date)
        dates = append(dates, date)
    }
    
    writeJSON(w, 200, dates)
}

// 4. Get all days for a specific year
func GetAllDaysForYear(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    year, err := strconv.Atoi(vars["year"])
    if err != nil {
        writeJSON(w, 400, map[string]string{"error": "Invalid year format"})
        return
    }
    
    if year != 2026 {
        writeJSON(w, 400, map[string]string{"error": "Only 2026 holidays are available"})
        return
    }
    
    query := `SELECT day FROM holidays WHERE year = $1 ORDER BY date`
    rows, err := db.Query(query, year)
    if err != nil {
        writeJSON(w, 500, map[string]string{"error": err.Error()})
        return
    }
    defer rows.Close()
    
    var days []string
    for rows.Next() {
        var day string
        rows.Scan(&day)
        days = append(days, day)
    }
    
    writeJSON(w, 200, days)
}

// 5. Check if today is a holiday
func IsTodayHoliday(w http.ResponseWriter, r *http.Request) {
    today := time.Now()
    currentYear := today.Year()
    todayDate := today.Format("January 2")
    
    query := `SELECT occasion FROM holidays WHERE year = $1 AND date = $2`
    var occasion string
    err := db.QueryRow(query, currentYear, todayDate).Scan(&occasion)
    
    response := IsHolidayResponse{}
    
    if err == nil {
        // It's a holiday
        response.IsHoliday = true
        response.Occasion = occasion
        response.Message = "🎉 Congratulations! You deserve a break. Enjoy " + occasion + "! 🎊"
    } else {
        // Not a holiday
        response.IsHoliday = false
        response.Message = "😊 I know you need a break, but hold on a bit longer. Keep working hard!"
    }
    
    writeJSON(w, 200, response)
}

// 6. Get the next holiday after today
func GetNextHoliday(w http.ResponseWriter, r *http.Request) {
    today := time.Now()
    currentYear := today.Year()
    todayStr := today.Format("January 2")
    
    query := `SELECT day, date, occasion FROM holidays 
              WHERE year = $1 AND date > $2 
              ORDER BY date LIMIT 1`
    
    var day, date, occasion string
    err := db.QueryRow(query, currentYear, todayStr).Scan(&day, &date, &occasion)
    
    if err != nil {
        writeJSON(w, 404, map[string]string{"message": "No more holidays this year"})
        return
    }
    
    // Calculate days until holiday
    holidayDate, _ := time.Parse("January 2", date)
    holidayDate = time.Date(currentYear, holidayDate.Month(), holidayDate.Day(), 0, 0, 0, 0, time.UTC)
    daysUntil := int(holidayDate.Sub(today).Hours() / 24)
    
    response := NextHolidayResponse{
        Day:       day,
        Date:      date,
        Occasion:  occasion,
        DaysUntil: daysUntil,
    }
    
    writeJSON(w, 200, response)
}

// 7. Get holidays this month
func GetThisMonthHolidays(w http.ResponseWriter, r *http.Request) {
    currentMonth := getCurrentMonth()
    currentYear := getCurrentYear()
    
    query := `SELECT day, date, occasion FROM holidays 
              WHERE year = $1 AND LOWER(date) LIKE $2 
              ORDER BY date`
    
    rows, err := db.Query(query, currentYear, "%"+currentMonth+"%")
    if err != nil {
        writeJSON(w, 500, map[string]string{"error": err.Error()})
        return
    }
    defer rows.Close()
    
    var holidays []HolidayResponse
    for rows.Next() {
        var h HolidayResponse
        rows.Scan(&h.Day, &h.Date, &h.Occasion)
        holidays = append(holidays, h)
    }
    
    writeJSON(w, 200, holidays)
}

// 8. Get holidays next month
func GetNextMonthHolidays(w http.ResponseWriter, r *http.Request) {
    currentMonth := getCurrentMonth()
    nextMonth := getNextMonth(currentMonth)
    currentYear := getCurrentYear()
    
    // Handle December to January rollover
    year := currentYear
    if nextMonth == "January" {
        year = currentYear + 1
    }
    
    query := `SELECT day, date, occasion FROM holidays 
              WHERE year = $1 AND LOWER(date) LIKE $2 
              ORDER BY date`
    
    rows, err := db.Query(query, year, "%"+nextMonth+"%")
    if err != nil {
        writeJSON(w, 500, map[string]string{"error": err.Error()})
        return
    }
    defer rows.Close()
    
    var holidays []HolidayResponse
    for rows.Next() {
        var h HolidayResponse
        rows.Scan(&h.Day, &h.Date, &h.Occasion)
        holidays = append(holidays, h)
    }
    
    writeJSON(w, 200, holidays)
}

// 9. Get holidays for a specific year (only 2026)
func GetHolidaysForSpecificYear(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    year, err := strconv.Atoi(vars["year"])
    if err != nil {
        writeJSON(w, 400, map[string]string{"error": "Invalid year format"})
        return
    }
    
    if year != 2026 {
        writeJSON(w, 400, map[string]string{"error": "Only 2026 holidays are available in the database"})
        return
    }
    
    query := `SELECT day, date, year, occasion FROM holidays WHERE year = $1 ORDER BY date`
    rows, err := db.Query(query, year)
    if err != nil {
        writeJSON(w, 500, map[string]string{"error": err.Error()})
        return
    }
    defer rows.Close()
    
    var holidays []Holiday
    for rows.Next() {
        var h Holiday
        rows.Scan(&h.Day, &h.Date, &h.Year, &h.Occasion)
        holidays = append(holidays, h)
    }
    
    writeJSON(w, 200, holidays)
}