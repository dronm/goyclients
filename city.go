package goyclients

type City struct {
	ID        int    `json:"id"`
	CountryID int    `json:"country_id"`
	Tile      string `json:"title"`
}

type CityFilter struct {
	ID        int `json:"id,omitempty"`
	CountryID int `json:"country_id"`
	CompanyID int `json:"company_id"`
}

func (c *YClients) Cities(filter *CityFilter) ([]*City, error) {
	resp := make([]*City, 0)
	if err := c.SendRequest(apiVersionEndpoint+"/cities", "GET", nil, filter, &resp, nil); err != nil {
		return nil, err
	}
	return resp, nil
}

