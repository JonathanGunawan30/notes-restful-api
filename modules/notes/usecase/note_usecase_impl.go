package usecase

import (
	"notes-restful-api/modules/notes/entities"
	"notes-restful-api/modules/notes/repository"
)

type noteUsecaseImpl struct {
	noteRepository repository.NoteRepository
}

func NewNoteUsecase(noteRepository repository.NoteRepository) NoteUsecase {
	return &noteUsecaseImpl{noteRepository}
}

func (usecase *noteUsecaseImpl) Create(note entities.Note) (entities.Note, error) {
	return usecase.noteRepository.Save(note)
}

func (usecase *noteUsecaseImpl) GetAll() ([]entities.Note, error) {
	return usecase.noteRepository.FindAll()
}

func (usecase *noteUsecaseImpl) FindById(id int) (entities.Note, error) {
	return usecase.noteRepository.FindByID(id)
}

func (usecase *noteUsecaseImpl) Update(id int, note entities.Note) (entities.Note, error) {
	return usecase.noteRepository.Update(id, note)
}

func (usecase *noteUsecaseImpl) Delete(id int) error {
	return usecase.noteRepository.Delete(id)
}
