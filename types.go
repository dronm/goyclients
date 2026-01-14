package goyclients


type CatalogRef struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

type Account struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	IsCash    bool   `json:"is_cash"`
	IsDefault bool   `json:"is_default"`
}

