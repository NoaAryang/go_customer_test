package repo

import (
	"database/sql"
	"go_customer_test/internal/customer/model"
)

type CustomerRepo interface {
	Create(c *model.Customer) error
	GetByID(id int) (*model.Customer, error)
	GetAll() ([]*model.Customer, error)
	Update(c *model.Customer) error
	Delete(id int) error
}

type customerRepo struct {
	db *sql.DB
}

func NewCustomerRepo(db *sql.DB) CustomerRepo {
	return &customerRepo{db: db}
}

func (r *customerRepo) Create(c *model.Customer) error {
	query := `
		INSERT INTO customer (name, email, dob, phone, nationality_id)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id
	`
	return r.db.QueryRow(query, c.Name, c.Email, c.DOB, c.Phone, c.NationalityID).
		Scan(&c.ID)
}

func (r *customerRepo) GetByID(id int) (*model.Customer, error) {
	c := &model.Customer{}
	query := `SELECT id, name, email, dob, phone, nationality_id FROM customer WHERE id=$1`
	err := r.db.QueryRow(query, id).Scan(&c.ID, &c.Name, &c.Email, &c.DOB, &c.Phone, &c.NationalityID)
	return c, err
}

func (r *customerRepo) GetAll() ([]*model.Customer, error) {
	rows, err := r.db.Query(`SELECT id, name, email, dob, phone, nationality_id FROM customer`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customers []*model.Customer
	for rows.Next() {
		c := &model.Customer{}
		if err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.DOB, &c.Phone, &c.NationalityID); err != nil {
			return nil, err
		}
		customers = append(customers, c)
	}
	return customers, nil
}

func (r *customerRepo) Update(c *model.Customer) error {
	query := `UPDATE customer SET name=$1, email=$2, dob=$3, phone=$4, nationality_id=$5 WHERE id=$6`
	_, err := r.db.Exec(query, c.Name, c.Email, c.DOB, c.Phone, c.NationalityID, c.ID)
	return err
}

func (r *customerRepo) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM customer WHERE id=$1`, id)
	return err
}
