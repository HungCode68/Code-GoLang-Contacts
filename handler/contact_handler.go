package handler

import (
	"contact/controller"
	"contact/model"
	"encoding/json"
	"net/http"
	"strconv"
)

type ContactHandler struct {
	ContactController controller.ContactController
}

func NewContactHandler(contactHandler controller.ContactController) *ContactHandler {
	return &ContactHandler{ContactController: contactHandler}
}

func (c *ContactHandler) GetAllContacts(res http.ResponseWriter, req *http.Request) {
	contact, err := c.ContactController.GetAllContacts()
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(contact)
}

func (c *ContactHandler) GetContactById(res http.ResponseWriter, req *http.Request) {
	idStr := req.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(res, "Invalid ID", http.StatusBadRequest)
		return
	}
	contact, err := c.ContactController.GetContactById(id)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(contact)
}

func (c *ContactHandler) CreateContact(res http.ResponseWriter, req *http.Request) {
	var newContact model.CreateContact
	err := json.NewDecoder(req.Body).Decode(&newContact)
	if err != nil {
		http.Error(res, "Invalid request payload", http.StatusBadRequest)
		return
	}
	contact, err := c.ContactController.CreateContact(newContact)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(contact)
}

func ( c*ContactHandler) UpdateContact(res http.ResponseWriter, req *http.Request) {
	idStr := req.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(res, "Invalid ID", http.StatusBadRequest)
		return
	}
	var updateContact model.UpdateContact
	err = json.NewDecoder(req.Body).Decode(&updateContact)
	if err != nil {
		http.Error(res, "Invalid request payload", http.StatusBadRequest)
		return
	}
	contact, err := c.ContactController.UpdateContact(id, updateContact)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(contact)
}

func (c *ContactHandler) DeleteAllContact(res http.ResponseWriter, req *http.Request) {
	err := c.ContactController.DeleteAllContact()
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(map[string]string{"message": "All contacts deleted successfully"})
}

func (c *ContactHandler) DeleteContactById(res http.ResponseWriter, req *http.Request) {
	idStr := req.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(res, "Invalid ID", http.StatusBadRequest)
		return
	}

	err = c.ContactController.DeleteContactById(id)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(map[string]string{"message": "Contact deleted successfully"})
}

func (c *ContactHandler) DeleteMultiContact(res http.ResponseWriter, req *http.Request) {
	var ids []int
	err := json.NewDecoder(req.Body).Decode(&ids)
	if err != nil {
		http.Error(res, "Invalid request payload", http.StatusBadRequest)
		return
	}
	err = c.ContactController.DeleteMultiContact(ids)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Header().Set("Content-Type", "application/json")
	json.NewEncoder(res).Encode(map[string]string{"message": "Contact deleted successfully"})

}
