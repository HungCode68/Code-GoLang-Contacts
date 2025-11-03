package model

import "database/sql"

type Contact struct {
	Id          int
	Name        string
	PhoneNumber string
	Note        sql.NullString
}

type CreateContact struct {
	Name string
	PhoneNumber string
	Note sql.NullString
}

type UpdateContact struct {
	Name string
	PhoneNumber string
	Note sql.NullString
}

type ContactResponse struct {
	Id          int         
	Name        string      
	PhoneNumber string      
	Note        sql.NullString
}