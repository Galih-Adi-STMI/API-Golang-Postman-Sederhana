package postmanv1

import(
	"github.com/faidfadjri/gostart/src/infrastructure/repositories"
)

// Postmanv1Usecase handles HTTP requests
type postmanv1Usecase struct {
	postmanv1Repository repositories.Postmanv1Repository
}

func NewPostmanv1Usecase(
	repo repositories.Postmanv1Repository,
) Postmanv1Usecase {
	return &postmanv1Usecase{
		postmanv1Repository: repo,
	}
}

func (t *postmanv1Usecase) DoSomething() error {
	return nil
}
