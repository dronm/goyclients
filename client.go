package goyclients

import "fmt"

type ClientAPI struct {
	client    *YClients
	companyID int
}

func (c *YClients) NewClientAPI(companyID int) *ClientAPI {
	return &ClientAPI{
		client:    c,
		companyID: companyID,
	}
}

type NewClient struct {
	Name         string            `json:"name"`          // Имя клиента (обязательное поле)
	Surname      string            `json:"surname"`       // Фамилия клиента
	Patronymic   string            `json:"patronymic"`    // Отчество клиента
	Phone        string            `json:"phone"`         // Телефон клиента (обязательное поле)
	Email        string            `json:"email"`         // Email клиента
	SexID        int               `json:"sex_id"`        // Пол клиента (1 - мужской, 2 - женский, 0 - не известен)
	ImportanceID int               `json:"importance_id"` // Класс важности клиента (0 - нет, 1 - бронза, 2 - серебро, 3 - золото)
	Discount     int               `json:"discount"`      // Скидка клиента
	Card         string            `json:"card"`          // Номер карты клиента
	BirthDate    APIDate           `json:"birth_date"`    // Дата рождения клиента в формате yyyy-mm-dd
	Comment      string            `json:"comment"`       // Комментарий
	Spent        int               `json:"spent"`         // Сколько потратил средств в компании на момент добавления
	Balance      int               `json:"balance"`       // Баланс клиента
	SMSCheck     int               `json:"sms_check"`     // 1 - Поздравлять с Днем Рождения по SMS, 0 - не поздравлять
	SMSNot       int               `json:"sms_not"`       // 1 - Исключить клиента из SMS рассылок, 0 - не исключать
	Categories   map[string]string `json:"categories"`    // Массив идентификаторов категорий клиента
	CustomFields map[string]string `json:"custom_fields"` // Массив дополнительных полей клиента в виде пар "api-key": "value"
}

type AddedClient struct {
	Name         string            `json:"name"`          // Имя клиента (обязательное поле)
	Surname      string            `json:"surname"`       // Фамилия клиента
	Patronymic   string            `json:"patronymic"`    // Отчество клиента
	Phone        string            `json:"phone"`         // Телефон клиента (обязательное поле)
	Email        string            `json:"email"`         // Email клиента
	SexID        int               `json:"sex_id"`        // Пол клиента (1 - мужской, 2 - женский, 0 - не известен)
	ImportanceID int               `json:"importance_id"` // Класс важности клиента (0 - нет, 1 - бронза, 2 - серебро, 3 - золото)
	Discount     int               `json:"discount"`      // Скидка клиента
	Card         string            `json:"card"`          // Номер карты клиента
	BirthDate    APIDate           `json:"birth_date"`    // Дата рождения клиента в формате yyyy-mm-dd
	Comment      string            `json:"comment"`       // Комментарий
	Spent        int               `json:"spent"`         // Сколько потратил средств в компании на момент добавления
	Balance      int               `json:"balance"`       // Баланс клиента
	SMSCheck     int               `json:"sms_check"`     // 1 - Поздравлять с Днем Рождения по SMS, 0 - не поздравлять
	SMSNot       int               `json:"sms_not"`       // 1 - Исключить клиента из SMS рассылок, 0 - не исключать
	Categories   map[string]string `json:"categories"`    // Массив идентификаторов категорий клиента
}

func (c *ClientAPI) Add(client *NewClient) (*AddedClient, error) {
	resp := &AddedClient{}
	if err := c.client.SendRequest(fmt.Sprintf("%s/clients/%d", apiVersionEndpoint, c.companyID), "POST", nil, client, &resp, nil); err != nil {
		return nil, err
	}
	return resp, nil
}

type Client struct {
	ID             int               `json:"id"`               // Идентификатор клиента
	Name           string            `json:"name"`             // Имя клиента
	Surname        string            `json:"surname"`          // Фамилия клиента
	Patronymic     string            `json:"patronymic"`       // Отчество клиента
	Phone          string            `json:"phone"`            // Телефон клиента (представлен как число)
	Email          string            `json:"email"`            // Email клиента
	Categories     []string          `json:"categories"`       // Категории клиента (представлен как массив строк)
	Sex            string            `json:"sex"`              // Пол клиента
	Discount       int               `json:"discount"`         // Скидка клиента
	Importance     string            `json:"importance"`       // Класс важности
	Card           string            `json:"card"`             // Номер карты клиента
	BirthDate      APIDate           `json:"birth_date"`       // Дата рождения (представлена как timestamp)
	Comment        string            `json:"comment"`          // Комментарий
	SMSCheck       int               `json:"sms_check"`        // 1 - Поздравлять с Днем Рождения по SMS, 0 - не поздравлять
	SMSNot         int               `json:"sms_not"`          // 1 - Исключить клиента из SMS рассылок, 0 - не исключать
	Spent          int               `json:"spent"`            // Сколько потратил средств в компании
	Balance        int               `json:"balance"`          // Баланс клиента
	Visits         int               `json:"visits"`           // Количество посещений
	LastChangeDate string            `json:"last_change_date"` // Дата последнего изменения
	CustomFields   map[string]string `json:"custom_fields"`    // Дополнительные поля (представлены как массив строк)
}

func (c *ClientAPI) GetByID(id int) (*Client, error) {
	resp := &Client{}
	if err := c.client.SendRequest(fmt.Sprintf("%s/client/%d/%d", apiVersionEndpoint, c.companyID, id), "GET", nil, nil, &resp, nil); err != nil {
		return nil, err
	}
	return resp, nil
}

type ClientFilter struct {
	Page             int      `json:"page"`                // Номер страницы
	PageSize         int      `json:"page_size,omitempty"` // Количество выводимых строк на странице. Максимум 200. (По умолчанию 25)
	Fields           []string `json:"fields"`              // Поля, которые нужно вернуть в ответе
	OrderBy          string   `json:"order_by"`            // По какому полю сортировать
	OrderByDirection string   `json:"order_by_direction"`  // Как сортировать (по возрастанию / по убыванию)
	Operation        string   `json:"operation,omitempty"` // Тип операции
	Filters          *struct {
		Type  string `json:"type"`
		State struct {
			Value []int
		} `json:"state"`
	} `json:"filters,omitempty"`
}

// Get returns client list
func (c *ClientAPI) Get(filter ClientFilter) ([]*Client, error) {
	resp := make([]*Client, 0)
	if err := c.client.SendRequest(fmt.Sprintf("%s/company/%d/clients/search", apiVersionEndpoint, c.companyID), "POST", nil, filter, &resp, nil); err != nil {
		return nil, err
	}
	return resp, nil
}
