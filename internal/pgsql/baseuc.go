package pgsql

import "github.com/MaksimTP/test/pkg/models"

func (c *Client) CreateNumber(r models.Number) error {
	s := c.GetSession()

	stmt := s.InsertInto("number").Columns("value").Values(r.Value)

	if _, err := stmt.Exec(); err != nil {
		return err
	}

	return nil
}

func (c *Client) GetAllNumbers() ([]models.Number, error) {
	s := c.GetSession()

	resp := []models.Number{}

	stmt := s.Select("*").From("number").OrderBy("value")

	if _, err := stmt.Load(&resp); err != nil {
		return resp, err
	}

	return resp, nil
}
