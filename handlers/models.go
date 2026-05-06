package handlers

import "time"

type Holiday struct {
    ID        int       `json:"id"`
    Day       string    `json:"day"`
    Date      string    `json:"date"`
    Year      int       `json:"year"`
    Occasion  string    `json:"occasion"`
    CreatedAt time.Time `json:"created_at"`
}

type HolidayResponse struct {
    Day      string `json:"day,omitempty"`
    Date     string `json:"date,omitempty"`
    Occasion string `json:"occasion,omitempty"`
    Year     int    `json:"year,omitempty"`
}

type IsHolidayResponse struct {
    IsHoliday bool   `json:"is_holiday"`
    Occasion  string `json:"occasion,omitempty"`
    Message   string `json:"message"`
}

type NextHolidayResponse struct {
    Day       string `json:"day"`
    Date      string `json:"date"`
    Occasion  string `json:"occasion"`
    DaysUntil int    `json:"days_until"`
}