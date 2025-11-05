package usecase

import (
	"errors"
	"time"

	"go_customer_test/internal/customer/model"
	"go_customer_test/internal/customer/repo"
)

type CustomerFamilyUsecase interface {
	Create(f *model.CustomerFamily) error
	GetByID(id int) (*model.CustomerFamily, error)
	GetAllByCustomerID(customerID int) ([]*model.CustomerFamily, error)
	Update(f *model.CustomerFamily) error
	Delete(id int) error
}

type customerFamilyUsecase struct {
	repo repo.CustomerFamilyRepo
}

func NewCustomerFamilyUsecase(r repo.CustomerFamilyRepo) CustomerFamilyUsecase {
	return &customerFamilyUsecase{repo: r}
}

func (uc *customerFamilyUsecase) Create(f *model.CustomerFamily) error {
	if f.Name == "" {
		return errors.New("name cannot be empty")
	}
	if f.Relation == "" {
		return errors.New("relation cannot be empty")
	}
	if f.DOB.IsZero() || f.DOB.After(time.Now()) {
		return errors.New("invalid DOB")
	}
	return uc.repo.Create(f)
}

func (uc *customerFamilyUsecase) GetByID(id int) (*model.CustomerFamily, error) {
	return uc.repo.GetByID(id)
}

func (uc *customerFamilyUsecase) GetAllByCustomerID(customerID int) ([]*model.CustomerFamily, error) {
	return uc.repo.GetAllByCustomerID(customerID)
}

func (uc *customerFamilyUsecase) Update(f *model.CustomerFamily) error {
	if f.ID == 0 {
		return errors.New("id is required")
	}
	return uc.repo.Update(f)
}

func (uc *customerFamilyUsecase) Delete(id int) error {
	if id == 0 {
		return errors.New("id is required")
	}
	return uc.repo.Delete(id)
}
