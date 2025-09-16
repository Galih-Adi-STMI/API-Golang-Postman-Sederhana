package postmanv1

import (
	"gorm.io/gorm"
)

// Postmanv1Repository handles data access
type postmanv1Repository struct {
	db *gorm.DB
}

func NewPostmanv1Repository(db *gorm.DB) Postmanv1Repository {
	return &postmanv1Repository{db: db}
}

func (r *postmanv1Repository) DoSomething() error {
	return nil
}
