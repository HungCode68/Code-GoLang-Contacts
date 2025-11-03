package controller

import (
	"contact/model"
	"contact/repository"
)

type ContactController struct {
	ContactRepo repository.ContactRepo
	 
}

func NewContacController(contactRepo repository.ContactRepo) *ContactController{
	return &ContactController{ContactRepo: contactRepo}
}

func (c *ContactController) GetAllContacts() ([]model.ContactResponse, error) {
	contact, err := c.ContactRepo.GetAllContacts()
	if err != nil {
		return nil, err
	}
	var contactSlice []model.ContactResponse
	for _, r := range contact{
		contactSlice = append(contactSlice, model.ContactResponse(r))
	}

	return contactSlice, nil

}

func (c *ContactController) GetContactById (id int) (model.ContactResponse, error) {
	contactRes, err := c.ContactRepo.GetContactById(id)
	if err != nil {
		return model.ContactResponse{}, err
	}
	return model.ContactResponse(contactRes), nil
}

func (c *ContactController) CreateContact(newContact model.CreateContact) (model.ContactResponse, error) {
	contactRes, err := c.ContactRepo.CreateContact(newContact)
	if err != nil {
		return model.ContactResponse{}, err
	}
	return model.ContactResponse(contactRes), nil
}

func (c *ContactController) UpdateContact(id int, contact model.UpdateContact) (model.ContactResponse, error) {
	contactRes, err := c.ContactRepo.UpdateContact(id, contact)
	if err != nil {
		return model.ContactResponse{}, err
	}
	return model.ContactResponse(contactRes), nil
}

func (c *ContactController) DeleteAllContact() error {
	err := c.ContactRepo.DeleteAllContact()
	if err != nil {
		return err
	}
	return nil
}

func (c *ContactController) DeleteContactById(id int) error {
	err := c.ContactRepo.DeleteContactById(id)
	if err != nil {
		return err
	}
	return nil
}

func (c *ContactController) DeleteMultiContact(ids []int) error {
	err := c.ContactRepo.DeleteMultiContact(ids)
	if err != nil {
		return err
	}
	return nil
}