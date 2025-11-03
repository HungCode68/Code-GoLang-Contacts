package main

import (
	"contact/controller"
	"contact/database"
	"contact/handler"
	"contact/repository"
	"log"
	"net/http"
)

func main() {
	db, err := database.InitDB()
	if err != nil {
		log.Fatal("Error connect with database !!", err)
	}

	ContactRepo := repository.NewContactDb(db)
	ContactControl := controller.NewContacController(ContactRepo)
	ContactHandler := handler.NewContactHandler(*ContactControl)

	http.HandleFunc("GET /contacts", ContactHandler.GetAllContacts)
	http.HandleFunc("/contacts/{id}", ContactHandler.GetContactById)
	http.HandleFunc("/contact/create", ContactHandler.CreateContact)
	http.HandleFunc("PUT /contact/{id}", ContactHandler.UpdateContact)
	http.HandleFunc("DELETE /contact/{id}", ContactHandler.DeleteContactById)
	http.HandleFunc("/contact/delete", ContactHandler.DeleteAllContact)
	http.HandleFunc("/contact/delete/{id}", ContactHandler.DeleteContactById)
	http.HandleFunc("/contact/delete-multi", ContactHandler.DeleteMultiContact)

	log.Println("Server is running on port 8081")
	error := http.ListenAndServe(":8081", nil)
	if error != nil {
		log.Fatal("Server Error !!", error)
	}
}