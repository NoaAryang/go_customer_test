package usecase

import (
	"errors"
	"time"

	"go_customer_test/internal/customer/model"
	"go_customer_test/internal/customer/repo"
)

type CustomerUsecase interface {
	Create(c *model.Customer) error
	GetByID(id int) (*model.Customer, error)
	GetAll() ([]*model.Customer, error)
	Update(c *model.Customer) error
	Delete(id int) error
}

type customerUsecase struct {
	repo       repo.CustomerRepo
	familyRepo repo.CustomerFamilyRepo
}

func NewCustomerUsecase(customerRepo repo.CustomerRepo, familyRepo repo.CustomerFamilyRepo) CustomerUsecase {
	return &customerUsecase{
		repo:       customerRepo,
		familyRepo: familyRepo,
	}
}
func (uc *customerUsecase) Create(c *model.Customer) error {
	if c.Name == "" {
		return errors.New("name cannot be empty")
	}
	if c.Email == "" {
		return errors.New("email cannot be empty")
	}
	if c.DOB.IsZero() || c.DOB.After(time.Now()) {
		return errors.New("invalid DOB")
	}

	if err := uc.repo.Create(c); err != nil {
		return err
	}

	for _, f := range c.Families {
		f.CustomerID = c.ID
		if err := uc.familyRepo.Create(f); err != nil {
			return err
		}
	}

	return nil
}

func (uc *customerUsecase) GetByID(id int) (*model.Customer, error) {
	return uc.repo.GetByID(id)
}

func (uc *customerUsecase) GetAll() ([]*model.Customer, error) {
	return uc.repo.GetAll()
}

func (uc *customerUsecase) Update(c *model.Customer) error {
	if c.ID == 0 {
		return errors.New("id is required")
	}
	return uc.repo.Update(c)
}

func (uc *customerUsecase) Delete(id int) error {
	if id == 0 {
		return errors.New("id is required")
	}
	return uc.repo.Delete(id)
}
