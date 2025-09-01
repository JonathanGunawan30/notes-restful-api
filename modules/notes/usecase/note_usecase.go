package usecase

import "notes-restful-api/modules/notes/entities"

type NoteUsecase interface {
	Create(note entities.Note) (entities.Note, error)
	GetAll() ([]entities.Note, error)
	FindById(id int) (entities.Note, error)
	Update(id int, note entities.Note) (entities.Note, error)
	Delete(id int) error
}
