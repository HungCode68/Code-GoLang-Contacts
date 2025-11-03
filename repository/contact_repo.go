package repository

import (
	"contact/model"
	"database/sql"
	"fmt"
)

type ContactRepo interface {
	GetAllContacts() ([]model.Contact, error)
	GetContactById(id int) (model.Contact, error)
	CreateContact(model.CreateContact) (model.Contact, error)
	UpdateContact(id int, contact model.UpdateContact) (model.Contact, error)
	DeleteAllContact() error
	DeleteContactById(id int) error
	DeleteMultiContact(ids []int) error
}

type ContactDb struct {
	db *sql.DB
}

func NewContactDb (db *sql.DB) ContactRepo{
	return &ContactDb{db: db}
}

func (c *ContactDb) GetAllContacts() ([]model.Contact, error) {
	rows, err := c.db.Query("SELECT Id, Name, PhoneNumber, Note FROM Contacts")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ContactSlice []model.Contact
	for rows.Next() {
		var contact model.Contact
		err := rows.Scan(&contact.Id, &contact.Name, &contact.PhoneNumber, &contact.Note)
		if err != nil {
			return nil, err
		}
		ContactSlice = append(ContactSlice, contact)
	}
	return ContactSlice, nil
}

func (c *ContactDb) GetContactById(id int) (model.Contact, error) {
	var contact model.Contact
	err := c.db.QueryRow("SELECT Id, Name, PhoneNumber, Note FROM Contacts WHERE Id= @p1", id).Scan(&contact.Id, &contact.Name, &contact.PhoneNumber, &contact.Note)
	if err != nil {
		return model.Contact{}, err
	}
	return contact, nil
}

func (c *ContactDb) CreateContact(newContact model.CreateContact) (model.Contact, error) {
	var Id int
	contact := "INSERT INTO Contacts (Name, PhoneNumber, Note) OUTPUT INSERTED.Id VALUES (@p1, @p2, @p3)"
	err := c.db.QueryRow(contact, newContact.Name, newContact.PhoneNumber, newContact.Note).Scan(&Id)
	if err != nil {
		return model.Contact{}, err
	}
	createContact := model.Contact{
		Id:          Id,
		Name:        newContact.Name,
		PhoneNumber: newContact.PhoneNumber,
		Note:        newContact.Note,
	}
	return createContact, nil
}

func (c *ContactDb) UpdateContact(id int, contact model.UpdateContact) (model.Contact, error) {
	updateContact := "UPDATE Contacts SET Name = @p1, PhoneNumber= @p2, Note = @p3 WHERE Id = @p4"
	result, err := c.db.Exec(updateContact, contact.Name, contact.PhoneNumber, contact.Note, id)
	if err != nil {
		return model.Contact{}, err
	}

	rowAffected, _ := result.RowsAffected()
	if rowAffected == 0 {
		return model.Contact{}, sql.ErrNoRows
	}
	updatedContact := model.Contact{
		Id:          id,
		Name:        contact.Name,
		PhoneNumber: contact.PhoneNumber,
		Note:        contact.Note,
	}
	return updatedContact, nil
}

func (c *ContactDb) DeleteAllContact() error {
	deleteAll := "DELETE FROM Contacts"
	_, err := c.db.Exec(deleteAll)
	if err != nil {
		return err
	}
	return nil
}

func (c *ContactDb) DeleteContactById(id int) error {
	deleteById := "DELETE FROM Contacts WHERE Id= @p1"
	result, err := c.db.Exec(deleteById, id)
	if err != nil {
		return err
	}
	rowAffect, _ := result.RowsAffected()
	if rowAffect == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (c *ContactDb) DeleteMultiContact(ids []int) error {
	if len(ids) == 0 {
		return nil
	}

	p := ""
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		if i > 0 {
			p += ","
		}
		p += fmt.Sprintf("@p%d", i+1)
		args[i] = id
	}

	deleteMulti := fmt.Sprintf("DELETE FROM Contacts WHERE Id IN (%s)", p)
	result, err := c.db.Exec(deleteMulti,args...)
	if err != nil {
		return err
	}
	rowAffected, _ := result.RowsAffected()
	if rowAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
