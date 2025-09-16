package handler

import "github.com/faidfadjri/gostart/src/app/usecases"

// Postmanv1Handler handles HTTP requests
type Postmanv1Handler struct {
	usecase usecases.Postmanv1Usecase
}

func NewPostmanv1Handler(u usecases.Postmanv1Usecase) *Postmanv1Handler {
	return &Postmanv1Handler{
		usecase: u,
	}
}