package models

import "time"

type Sign_up_request struct {
	Mail     string `json:"mail"`
	Login    string `json:"login"`
	Password string `json:"password"`
}

type Confirm_email_request struct {
	Mail     string `json:"mail"`
	Password string `json:"password"`
}

type User struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Login    string `json:"login"`
}

type Temp_user struct {
	Id             int       `json:"int"`
	Email          string    `json:"email"`
	Email_password string    `json:"email_password"`
	Login          string    `json:"login"`
	Temp_code      string    `json:"temp_code"`
	Finish_time    time.Time `json:"finish_time"`
}

type Sign_out_request struct {
	Mail string `json:"mail"`
}

type Prediction struct {
	Id          int       `json:"id"`
	User_email  string    `json:"user_email"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
	Weather     string    `json:"weather"`
	Precent     int       `json:"precent"`
}

type New_prediction struct {
	User_email  string `json:"user_email"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Date        string `json:"date"`
	Weather     string `json:"weather"`
	Precent     int    `json:"precent"`
}

type Index struct {
	Id int `json:"id"`
}

type Row struct {
	Mail string `json:"mail"`
}

type View_Predictions struct {
	Login       string       `json:"login"`
	Predictions []Prediction `json:"predictions"`
}
