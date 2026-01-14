package goyclients

import "fmt"

type ServiceAPI struct {
	client    *YClients
	companyID int
}

// NewServiceAPI creates a new ServiceAPI instance
func (c *YClients) NewServiceAPI(companyID int) *ServiceAPI {
	return &ServiceAPI{
		client:    c,
		companyID: companyID,
	}
}

type Service struct {
	ID           int     `json:"id"`             // Идентификатор услуги
	CategoryID   int     `json:"category_id"`    // Идентификатор категории, в которой состоит услуга
	Title        string  `json:"title"`          // Название категории
	PriceMin     float64 `json:"price_min"`      // Минимальная цена на услугу
	PriceMax     float64 `json:"price_max"`      // Максимальная цена на услугу
	Duration     int     `json:"duration"`       // Длительность услуги, по умолчанию равна 3600 секундам
	ServiceType  int     `json:"service_type"`   // 1 - доступна для онлайн записи, 0 - не доступна
	Comment      string  `json:"comment"`        // комментарий у услуге
	APIServiceID int     `json:"api_service_id"` // Внешний идентификатор услуги
	Weight       float64 `json:"weight"`         // Вес категории (используется для сортировки категорий при отображении)
	Staff        []struct {
		ID           int `json:"id"`
		SeanceLength int `json:"seance_length"`
	} `json:"staff"` // Список сотрудников, оказывающих услугу и длительность сеанса
	// ImageGroup ImageGroup `json:"image_group"` // Группа изображений услуги
}

type NewService struct {
	Title                  string  `json:"title"`                    // Название услуги
	CategoryID             int     `json:"category_id"`              // ID категории услуг
	PriceMin               float64 `json:"price_min"`                // Минимальная стоимость услуги
	PriceMax               float64 `json:"price_max"`                // Максимальная стоимость услуги
	Duration               int     `json:"duration"`                 // Длительность услуги, по умолчанию равна 3600 секундам
	TechnicalBreakDuration *int    `json:"technical_break_duration"` // Длительность технического перерыва
	Discount               float64 `json:"discount"`                 // Скидка при оказании услуги
	Comment                string  `json:"comment"`                  // Комментарий к услуге
	Weight                 float64 `json:"weight"`                   // Вес услуги (используется для сортировки услуг при отображении)
	ServiceType            int     `json:"service_type"`             // Доступна ли для онлайн записи услуга. 1 - доступна, 0 не доступна.
	APIServiceID           string  `json:"api_service_id"`           // Внешний идентификатор услуги
	Staff                  []struct {
		ID           int `json:"id"`
		SeanceLength int `json:"seance_length"`
	} `json:"staff"` // Список сотрудников, оказывающих услугу и длительность сеанса
}

type AddedService struct {
	ID                     int     `json:"id"`                       // Идентификатор услуги
	SalonServiceID         int     `json:"salon_service_id"`         // Идентификатор услуги для компании в сети
	Title                  string  `json:"title"`                    // Название услуги
	CategoryID             int     `json:"category_id"`              // Идентификатор категории, в которой состоит услуги
	PriceMin               float64 `json:"price_min"`                // Минимальная цена на услугу
	PriceMax               float64 `json:"price_max"`                // Максимальная цена на услугу
	Duration               int     `json:"duration"`                 // Длительность услуги, по умолчанию равна 3600 секундам
	TechnicalBreakDuration int     `json:"technical_break_duration"` // Длительность технического перерыва
	Discount               float64 `json:"discount"`                 // Скидка
	Comment                string  `json:"comment"`                  // Комментарий к услуге
	Weight                 float64 `json:"weight"`                   // Вес услуги (используется для сортировки категорий при отображении)
	Active                 int     `json:"active"`                   // 1 - доступна для онлайн записи, 0 - не доступна
	APIID                  string  `json:"api_id"`                   // Внешний идентификатор услуги
}

func (c *ServiceAPI) Add(service *NewService) (*AddedService, error) {
	resp := &AddedService{}
	if err := c.client.SendRequest(fmt.Sprintf("%s/services/%d", apiVersionEndpoint, c.companyID), "POST", nil, service, &resp, nil); err != nil {
		return nil, err
	}
	return resp, nil
}

type UpdateService struct {
	Title                         string   `json:"title"`
	BookingTitle                  string   `json:"booking_title"`
	CategoryID                    int      `json:"category_id"`
	PriceMin                      float64  `json:"price_min"`
	PriceMax                      float64  `json:"price_max"`
	Duration                      int      `json:"duration"`
	TechnicalBreakDuration        *int     `json:"technical_break_duration"`
	Discount                      float64  `json:"discount"`
	Comment                       string   `json:"comment"`
	IsMulti                       bool     `json:"is_multi"`
	TaxVariant                    int      `json:"tax_variant"`
	VatID                         int      `json:"vat_id"`
	IsNeedLimitDate               bool     `json:"is_need_limit_date"`
	DateFrom                      string   `json:"date_from"`
	DateTo                        string   `json:"date_to"`
	Dates                         []string `json:"dates"`
	SeanceSearchStart             int      `json:"seance_search_start"`
	SeanceSearchFinish            int      `json:"seance_search_finish"`
	Step                          int      `json:"step"`
	SeanceSearchStep              int      `json:"seance_search_step"`
	Weight                        int      `json:"weight"`
	ServiceType                   int      `json:"service_type"`
	APIServiceID                  int      `json:"api_service_id"`
	OnlineInvoicingStatus         int      `json:"online_invoicing_status"`
	PricePrepaidPercent           int      `json:"price_prepaid_percent"`
	PricePrepaidAmount            int      `json:"price_prepaid_amount"`
	AbonementRestrictionValue     int      `json:"abonement_restriction_value"`
	IsAbonementAutopaymentEnabled int      `json:"is_abonement_autopayment_enabled"`
	AutopaymentBeforeVisitTime    int      `json:"autopayment_before_visit_time"`
}

// Update modifies the existing service.
func (c *ServiceAPI) Update(id int, service *UpdateService) ([]*AddedService, error) {
	resp := make([]*AddedService, 0)
	if err := c.client.SendRequest(fmt.Sprintf("%s/company/%d/services/%d", apiVersionEndpoint, c.companyID, id), "PATCH", nil, service, &resp, nil); err != nil {
		return nil, err
	}
	return resp, nil
}

type ServiceFilter struct {
	StaffID    int `json:"staff_id"`
	CategoryID int `json:"category_id"`
}

// Get returns a list of services
func (c *ServiceAPI) Get(id *int, filter *ServiceFilter) ([]*Service, error) {
	resp := make([]*Service, 0)
	serviceID := ""
	if id != nil {
		serviceID = fmt.Sprintf("%d", *id)
	}
	if err := c.client.SendRequest(fmt.Sprintf("%s/company/%d/services/%s", apiVersionEndpoint, c.companyID, serviceID), "GET", nil, nil, &resp, nil); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *ServiceAPI) Delete(id int) error {
	if err := c.client.SendRequest(fmt.Sprintf("%s/services/%d", apiVersionEndpoint, c.companyID), "DELETE", nil, nil, nil, nil); err != nil {
		return err
	}
	return nil
}
