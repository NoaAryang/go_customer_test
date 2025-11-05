package model

import "go_customer_test/helper"

type CustomerFamily struct {
	ID         int         `json:"id"`
	CustomerID int         `json:"customer_id"`
	Name       string      `json:"name"`
	DOB        helper.Date `json:"dob"`
	Relation   string      `json:"relation"`
}
