package goyclients

import "fmt"

// Компании
// Для работы с компаниями используются следующие методы

type CompanyAPI struct {
	client    *YClients
}

func (c *YClients) NewCompanyAPI() *CompanyAPI {
	return &CompanyAPI{
		client:    c,
	}
}
type Company struct {
	ID                 int         `json:"id"`                   // "1050",
	Tile               string      `json:"title"`                // "Ля Визаж",
	ShortDescr         string      `json:"short_descr"`          // "Салон красоты",
	Logo               string      `json:"logo"`                 // "https://yclients.com/images/no-master.png",
	Active             int         `json:"active"`               // "1",
	Phone              string      `json:"phone"`                // "+7 495 509-24-46",
	CountryID          int         `json:"country_id"`           //: 1,
	Schedule           string      `json:"schedule"`             // "",
	Country            string      `json:"country"`              // "Россия",
	CityID             int         `json:"city_id"`              // 1,
	City               string      `json:"city"`                 // "Москва",
	TimezoneName       string      `json:"timezone_name"`        // "Europe/Moscow",
	Address            string      `json:"address"`              // "Талалихина, д. 1, к. 2",
	CoordinateLat      float64     `json:"coordinate_lat"`       // "55.735662",
	CoordinateLon      float64     `json:"coordinate_lon"`       // "37.678218",
	PhoneConfirmation  bool        `json:"phone_confirmation"`   // true,
	ActiveStaffCount   int         `json:"active_staff_count"`   // 2,
	NextSlot           APIDateTime `json:"next_slot"`            // "2023-03-23T10:10:00+0300",
	AppIos             string      `json:"app_ios"`              // "",
	AppAndroid         string      `json:"app_android"`          // "",
	CurrencyShortTitle string      `json:"currency_short_title"` // "р",
	GroupPriority      int         `json:"group_priority"`       // 900
}

type CompanyFilter struct {
	ID     int  `json:"id,omitempty"`
	My     int  `json:"my,omitempty"`
	Active bool `json:"active,omitempty"`
	CityID int  `json:"city_id,omitempty"`
	Page   int  `json:"page,omitempty"`
	Count  int  `json:"count,omitempty"`
}

// GetList retrieves all companies collection.
func (c *CompanyAPI) GetList(filter *CompanyFilter) ([]*Company, error) {
	resp := make([]*Company, 0)
	if err := c.client.SendRequest(apiVersionEndpoint+"/companies", "GET", nil, filter, &resp, nil); err != nil {
		return nil, err
	}
	return resp, nil
}

// Get retrieves one company data
func (c *CompanyAPI) Get(id int) ([]*Company, error) {
	resp := make([]*Company, 0)
	if err := c.client.SendRequest(fmt.Sprintf("%s/company/%d",apiVersionEndpoint, id), "GET", nil, nil, &resp, nil); err != nil {
		return nil, err
	}
	return resp, nil
}

//missing methods: Delete, Update, Add
