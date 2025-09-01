package repository

import (
	"errors"
	"notes-restful-api/modules/notes/entities"
)

var ErrNoteNotFound = errors.New("note not found")

type NoteRepository interface {
	Save(note entities.Note) (entities.Note, error)
	FindAll() ([]entities.Note, error)
	FindByID(id int) (entities.Note, error)
	Delete(id int) error
	Update(id int, note entities.Note) (entities.Note, error)
}
