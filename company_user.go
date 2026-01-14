package goyclients

import "fmt"

type CompanyUser struct {
	ID             int    `json:"id"`               // Id пользователя
	Name           string `json:"name"`             // Имя пользователя
	Phone          string `json:"phone"`            // Телефон пользоватя
	Email          string `json:"email"`            // Почтовый адрес пользователя
	Information    string `json:"information"`      // Информация о пользователе
	IsApproved     bool   `json:"is_approved"`      // Принял ли пользователь приглашение к управлению филиалом
	IsNonDeletable bool   `json:"is_non_deletable"` // Является ли пользователь неудаляемым
	UserRoleSlug   string `json:"user_role_slug"`   // Роль пользователя в филиале (доступно только для типа бизнеса "Красота")
}

func (c *YClients) CompanyUsers(companyID int) ([]*CompanyUser, error) {
	resp := make([]*CompanyUser, 0)
	if err := c.SendRequest(fmt.Sprintf("%s/company/%d/users", apiVersionEndpoint, companyID), "GET", nil, nil, &resp, nil); err != nil {
		return nil, err
	}
	return resp, nil
}
