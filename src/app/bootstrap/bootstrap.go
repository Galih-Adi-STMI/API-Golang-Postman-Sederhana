package bootstrap

import (
	"log"
	"gorm.io/gorm"
	database "github.com/faidfadjri/gostart/src/infrastructure/databases"
	"github.com/faidfadjri/gostart/src/infrastructure/repositories"
	"github.com/faidfadjri/gostart/src/interface/handler"
	"github.com/faidfadjri/gostart/src/app/usecases"
)

type Dependencies struct {
	Postmanv1Handler *handler.Postmanv1Handler
	DB *gorm.DB
}

func InitDependencies() *Dependencies {

    db, err := database.ConnectDB()

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Repositories
	postmanv1Repo := repositories.NewPostmanv1Repository(db)

	// Usecases
	postmanv1Usecase := usecases.NewPostmanv1Usecase(postmanv1Repo)

	// Handlers
	postmanv1Handler := handler.NewPostmanv1Handler(postmanv1Usecase)

	return &Dependencies{
		Postmanv1Handler: postmanv1Handler,
		DB: db,
	}
}
