package models

type AttendanceStatus string

const (
	Attending AttendanceStatus = "Attending"
	Cancelled AttendanceStatus = "Cancelled"
	Register  AttendanceStatus = "Register"
)
