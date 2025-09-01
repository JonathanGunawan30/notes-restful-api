package repository

import (
	"errors"
	"notes-restful-api/modules/notes/entities"

	"gorm.io/gorm"
)

type noteRepositoryImpl struct {
	DB *gorm.DB
}

func NewNoteRepository(DB *gorm.DB) NoteRepository {
	return &noteRepositoryImpl{DB: DB}
}

func (repository *noteRepositoryImpl) Save(note entities.Note) (entities.Note, error) {
	if err := repository.DB.Create(&note).Error; err != nil {
		return entities.Note{}, err
	}
	return note, nil
}

func (repository *noteRepositoryImpl) FindAll() ([]entities.Note, error) {
	var notes []entities.Note
	if err := repository.DB.Find(&notes).Error; err != nil {
		return nil, err
	}
	return notes, nil
}

func (repository *noteRepositoryImpl) FindByID(id int) (entities.Note, error) {
	var note entities.Note
	result := repository.DB.Take(&note, "id = ?", id)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return entities.Note{}, ErrNoteNotFound
	}

	if result.Error != nil {
		return entities.Note{}, result.Error
	}

	return note, nil
}

func (repository *noteRepositoryImpl) Delete(id int) error {
	result := repository.DB.Delete(&entities.Note{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrNoteNotFound
	}

	return nil
}

func (repository *noteRepositoryImpl) Update(id int, note entities.Note) (entities.Note, error) {
	result := repository.DB.Model(&entities.Note{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"title":   note.Title,
			"content": note.Content,
		})

	if result.Error != nil {
		return entities.Note{}, result.Error
	}

	if result.RowsAffected == 0 {
		return entities.Note{}, ErrNoteNotFound
	}

	var updated entities.Note
	if err := repository.DB.First(&updated, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entities.Note{}, ErrNoteNotFound
		}
		return entities.Note{}, err
	}

	return note, nil
}
