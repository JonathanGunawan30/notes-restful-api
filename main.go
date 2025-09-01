package main

import (
	"notes-restful-api/config"
	"notes-restful-api/modules/notes/handler"
	"notes-restful-api/modules/notes/repository"
	"notes-restful-api/modules/notes/usecase"
	"notes-restful-api/pkg/database"
	"notes-restful-api/pkg/server"

	"github.com/sirupsen/logrus"
)

func main() {
	log := logrus.New()
	log.SetFormatter(&logrus.JSONFormatter{})
	log.SetLevel(logrus.InfoLevel)

	cfg, err := config.LoadConfig()
	if err != nil {
		log.WithError(err).Fatal("Failed to load configuration file")
	}

	db := database.NewPostgresDatabase()
	err = db.Connect(cfg.Database.URL)
	if err != nil {
		log.WithError(err).Fatal("Failed to connect to database")
	}
	defer db.Close()

	srv := server.NewFiberServer(cfg)

	repo := repository.NewNoteRepository(db.Gorm)
	noteUsecase := usecase.NewNoteUsecase(repo)
	noteHttpHandler := handler.NewNoteHttpHandler(srv.GetEngine(), noteUsecase)

	noteHttpHandler.RegisterRoutes()

	log.WithField("port", cfg.Server.Port).Info("Server is running")
	if err := srv.Start(); err != nil {
		log.WithError(err).Fatal("Failed to start server")
	}
}
