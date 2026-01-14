package goyclients

import (
	"encoding/json"
	"fmt"
)

type FinTransaction struct {
	ID             int             `json:"id"`          // number ID транзакции
	DocumentID     int             `json:"document_id"` // number ID документа
	Expense        *CatalogRef     `json:"expense"`     // Тип платежа
	Date           APIDateTime     `json:"date"`        // Дата создания транзакции
	Amount         float32         `json:"amount"`      // Сумма транзакции
	Comment        string          `json:"comment"`     // Комментарий
	Master         json.RawMessage `json:"master"`      // Сотрудник
	Supplier       json.RawMessage `json:"supplier"`    // Контрагент
	Account        *Account        `json:"account"`     // Касса
	Client         *CatalogRef     `json:"client"`      // Клиент
	LastChangeDate APIDateTime     `json:"last_change_date"`
	RecordID       int             `json:"record_id"`      // Идентификатор записи
	VisitID        int             `json:"visit_id"`       // Идентификатор визита
	SoldItemID     int             `json:"sold_item_id"`   // Идентификатор проданного товара/услуги
	SoldItemType   string          `json:"sold_item_type"` // Тип сущности продаджи (товар/услуга)
}

type FinTransactionFilter struct {
	Page       int     `json:"page,omitempty"`        // Номер страницы
	Count      int     `json:"count,omitempty"`       // Количество клиентов на странице
	AccountID  int     `json:"account_id,omitempty"`  // ID кассы
	SupplierID int     `json:"supplier_id,omitempty"` // ID контрагента
	ClientID   int     `json:"client_id,omitempty"`   // ID клиента
	UserID     int     `json:"user_id,omitempty"`     // ID пользователя
	MasterID   int     `json:"master_id,omitempty"`   // ID сотрудника
	Type       string  `json:"type,omitempty"`        // тип транзакции
	RealMoney  bool    `json:"real_money,omitempty"`  // транзакция реальными деньгами
	Deleted    bool    `json:"deleted,omitempty"`     // была ли удалена транзакция
	StartDate  APIDate `json:"start_date"`            // дата начала периода
	EndDate    APIDate `json:"end_date"`              // дата окончания периода
	BalanceIs  int     `json:"balance_is,omitempty"`  // 0 - любой баланс, 1 - положительный, 2 - оттрицательный
	DocumentID int     `json:"document_id,omitempty"` // идентификатор документа
}

func (c *YClients) Transactions(companyID int, filter *FinTransactionFilter) ([]*FinTransaction, error) {
	resp := make([]*FinTransaction, 0)
	if err := c.SendRequest(fmt.Sprintf("%s/company/transactions/%d", apiVersionEndpoint, companyID), "GET", nil, filter, &resp, nil); err != nil {
		return nil, err
	}
	return resp, nil
}
