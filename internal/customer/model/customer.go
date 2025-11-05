package model

import "go_customer_test/helper"

type Customer struct {
	ID            int               `json:"id"`
	NationalityID int               `json:"nationality_id"`
	Name          string            `json:"name"`
	DOB           helper.Date       `json:"dob"`
	Phone         string            `json:"phone"`
	Email         string            `json:"email"`
	Families      []*CustomerFamily `json:"families,omitempty"`
}
