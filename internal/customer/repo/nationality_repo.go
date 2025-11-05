package repo

import (
	"database/sql"
	"go_customer_test/internal/customer/model"
)

type NationalityRepo interface {
	Create(n *model.Nationality) error
	GetByID(id int) (*model.Nationality, error)
	GetAll() ([]*model.Nationality, error)
	Update(n *model.Nationality) error
	Delete(id int) error
}

type nationalityRepo struct {
	db *sql.DB
}

func NewNationalityRepo(db *sql.DB) NationalityRepo {
	return &nationalityRepo{db: db}
}

func (r *nationalityRepo) Create(n *model.Nationality) error {
	query := `INSERT INTO nationality (name, code) VALUES ($1, $2)`
	_, err := r.db.Exec(query, n.Name, n.Code)
	return err
}

func (r *nationalityRepo) GetByID(id int) (*model.Nationality, error) {
	n := &model.Nationality{}
	query := `SELECT id, name, code FROM nationality WHERE id=$1`
	err := r.db.QueryRow(query, id).Scan(&n.ID, &n.Name, &n.Code)
	return n, err
}

func (r *nationalityRepo) GetAll() ([]*model.Nationality, error) {
	rows, err := r.db.Query(`SELECT id, name, code FROM nationality`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nationalities []*model.Nationality
	for rows.Next() {
		n := &model.Nationality{}
		if err := rows.Scan(&n.ID, &n.Name, &n.Code); err != nil {
			return nil, err
		}
		nationalities = append(nationalities, n)
	}
	return nationalities, nil
}

func (r *nationalityRepo) Update(n *model.Nationality) error {
	query := `UPDATE nationality SET name=$1, code=$2 WHERE id=$3`
	_, err := r.db.Exec(query, n.Name, n.Code, n.ID)
	return err
}

func (r *nationalityRepo) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM nationality WHERE id=$1`, id)
	return err
}
