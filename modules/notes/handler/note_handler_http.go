package handler

import (
	"errors"
	"notes-restful-api/modules/notes/entities"
	"notes-restful-api/modules/notes/models"
	"notes-restful-api/modules/notes/repository"
	"notes-restful-api/modules/notes/usecase"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type noteHandlerHttp struct {
	app      *fiber.App
	usecase  usecase.NoteUsecase
	validate *validator.Validate
}

func NewNoteHttpHandler(app *fiber.App, usecase usecase.NoteUsecase) NoteHandler {
	return &noteHandlerHttp{
		app:      app,
		usecase:  usecase,
		validate: validator.New(),
	}
}

func (handler *noteHandlerHttp) GetAll(ctx *fiber.Ctx) error {
	notes, err := handler.usecase.GetAll()
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"data":        nil,
			"status_code": fiber.StatusInternalServerError,
			"message":     err.Error(),
		})
	}

	var noteResponses []models.NoteResponse
	for _, note := range notes {
		noteResponses = append(noteResponses, models.NoteResponse{
			Id:      note.Id,
			Title:   note.Title,
			Content: note.Content,
		})
	}

	return ctx.JSON(fiber.Map{
		"data":        noteResponses,
		"status_code": fiber.StatusOK,
		"message":     "Notes retrieved successfully",
	})
}

func (handler *noteHandlerHttp) Create(ctx *fiber.Ctx) error {
	var request models.NoteCreateRequest
	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"data":        nil,
			"status_code": fiber.StatusBadRequest,
			"message":     "Cannot parse JSON",
		})
	}

	if err := handler.validate.Struct(request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"data":        nil,
			"status_code": fiber.StatusBadRequest,
			"message":     err.Error(),
		})
	}

	noteEntity := entities.Note{
		Title:   request.Title,
		Content: request.Content,
	}

	newNote, err := handler.usecase.Create(noteEntity)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"data":        nil,
			"status_code": fiber.StatusInternalServerError,
			"message":     err.Error(),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"data": models.NoteResponse{
			Id:        newNote.Id,
			Title:     newNote.Title,
			Content:   newNote.Content,
			CreatedAt: newNote.CreatedAt,
			UpdatedAt: newNote.UpdatedAt,
		},
		"status_code": fiber.StatusCreated,
		"message":     "Note created successfully",
	})

}

func (handler *noteHandlerHttp) Update(ctx *fiber.Ctx) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"data":        nil,
			"status_code": fiber.StatusBadRequest,
			"message":     "Invalid ID",
		})
	}

	var request models.NoteUpdateRequest
	if err := ctx.BodyParser(&request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"data":        nil,
			"status_code": fiber.StatusBadRequest,
			"message":     "Cannot parse JSON",
		})
	}

	if err := handler.validate.Struct(request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"data":        nil,
			"status_code": fiber.StatusBadRequest,
			"message":     err.Error(),
		})
	}

	noteEntity := entities.Note{
		Title:   request.Title,
		Content: request.Content,
	}

	updated, err := handler.usecase.Update(id, noteEntity)
	if err != nil {
		if errors.Is(err, repository.ErrNoteNotFound) {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"data":        nil,
				"status_code": fiber.StatusNotFound,
				"message":     err.Error(),
			})
		}

		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"data":        nil,
			"status_code": fiber.StatusInternalServerError,
			"message":     err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": models.NoteResponse{
			Id:        updated.Id,
			Title:     updated.Title,
			Content:   updated.Content,
			CreatedAt: updated.CreatedAt,
			UpdatedAt: updated.UpdatedAt,
		},
		"status_code": fiber.StatusOK,
		"message":     "Note updated successfully",
	})
}

func (handler *noteHandlerHttp) Delete(ctx *fiber.Ctx) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"data":        nil,
			"status_code": fiber.StatusBadRequest,
			"message":     "Invalid ID",
		})
	}

	err = handler.usecase.Delete(id)
	if err != nil {
		if errors.Is(err, repository.ErrNoteNotFound) {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"data":        nil,
				"status_code": fiber.StatusNotFound,
				"message":     err.Error(),
			})
		}

		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"data":        nil,
			"status_code": fiber.StatusInternalServerError,
			"message":     err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"data":        nil,
		"status_code": fiber.StatusOK,
		"message":     "Note deleted successfully",
	})
}

func (handler *noteHandlerHttp) FindById(ctx *fiber.Ctx) error {
	id, err := strconv.Atoi(ctx.Params("id"))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"data":        nil,
			"status_code": fiber.StatusBadRequest,
			"message":     "Invalid ID",
		})
	}

	note, err := handler.usecase.FindById(id)
	if err != nil {
		if errors.Is(err, repository.ErrNoteNotFound) {
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"data":        nil,
				"status_code": fiber.StatusNotFound,
				"message":     err.Error(),
			})
		}

		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"data":        nil,
			"status_code": fiber.StatusNotFound,
			"message":     err.Error(),
		})
	}

	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": models.NoteResponse{
			Id:        note.Id,
			Title:     note.Title,
			Content:   note.Content,
			CreatedAt: note.CreatedAt,
			UpdatedAt: note.UpdatedAt,
		},
		"status_code": fiber.StatusOK,
		"message":     "Note retrieved successfully",
	})
}

func (handler *noteHandlerHttp) RegisterRoutes() {
	handler.app.Get("/api/notes", handler.GetAll)
	handler.app.Post("/api/notes", handler.Create)
	handler.app.Put("/api/notes/:id", handler.Update)
	handler.app.Delete("/api/notes/:id", handler.Delete)
	handler.app.Get("/api/notes/:id", handler.FindById)
}
