package repo

import (
	"database/sql"
	"go_customer_test/internal/customer/model"
)

type CustomerFamilyRepo interface {
	Create(f *model.CustomerFamily) error
	GetByID(id int) (*model.CustomerFamily, error)
	GetAllByCustomerID(customerID int) ([]*model.CustomerFamily, error)
	Update(f *model.CustomerFamily) error
	Delete(id int) error
}

type customerFamilyRepo struct {
	db *sql.DB
}

func NewCustomerFamilyRepo(db *sql.DB) CustomerFamilyRepo {
	return &customerFamilyRepo{db: db}
}

func (r *customerFamilyRepo) Create(f *model.CustomerFamily) error {
	query := `INSERT INTO customer_family (customer_id, name, dob, relation) VALUES ($1,$2,$3,$4)`
	_, err := r.db.Exec(query, f.CustomerID, f.Name, f.DOB, f.Relation)
	return err
}

func (r *customerFamilyRepo) GetByID(id int) (*model.CustomerFamily, error) {
	f := &model.CustomerFamily{}
	query := `SELECT id, customer_id, name, dob, relation FROM customer_family WHERE id=$1`
	err := r.db.QueryRow(query, id).Scan(&f.ID, &f.CustomerID, &f.Name, &f.DOB, &f.Relation)
	return f, err
}

func (r *customerFamilyRepo) GetAllByCustomerID(customerID int) ([]*model.CustomerFamily, error) {
	rows, err := r.db.Query(`SELECT id, customer_id, name, dob, relation FROM customer_family WHERE customer_id=$1`, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var families []*model.CustomerFamily
	for rows.Next() {
		f := &model.CustomerFamily{}
		if err := rows.Scan(&f.ID, &f.CustomerID, &f.Name, &f.DOB, &f.Relation); err != nil {
			return nil, err
		}
		families = append(families, f)
	}
	return families, nil
}

func (r *customerFamilyRepo) Update(f *model.CustomerFamily) error {
	query := `UPDATE customer_family SET customer_id=$1, name=$2, dob=$3, relation=$4 WHERE id=$5`
	_, err := r.db.Exec(query, f.CustomerID, f.Name, f.DOB, f.Relation, f.ID)
	return err
}

func (r *customerFamilyRepo) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM customer_family WHERE id=$1`, id)
	return err
}
