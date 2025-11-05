package usecase

import (
	"errors"

	"go_customer_test/internal/customer/model"
	"go_customer_test/internal/customer/repo"
)

type NationalityUsecase interface {
	Create(n *model.Nationality) error
	GetByID(id int) (*model.Nationality, error)
	GetAll() ([]*model.Nationality, error)
	Update(n *model.Nationality) error
	Delete(id int) error
}

type nationalityUsecase struct {
	repo repo.NationalityRepo
}

func NewNationalityUsecase(r repo.NationalityRepo) NationalityUsecase {
	return &nationalityUsecase{repo: r}
}

func (uc *nationalityUsecase) Create(n *model.Nationality) error {
	if n.Name == "" {
		return errors.New("name cannot be empty")
	}
	return uc.repo.Create(n)
}

func (uc *nationalityUsecase) GetByID(id int) (*model.Nationality, error) {
	return uc.repo.GetByID(id)
}

func (uc *nationalityUsecase) GetAll() ([]*model.Nationality, error) {
	return uc.repo.GetAll()
}

func (uc *nationalityUsecase) Update(n *model.Nationality) error {
	if n.ID == 0 {
		return errors.New("id is required")
	}
	return uc.repo.Update(n)
}

func (uc *nationalityUsecase) Delete(id int) error {
	if id == 0 {
		return errors.New("id is required")
	}
	return uc.repo.Delete(id)
}
