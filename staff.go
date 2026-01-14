package goyclients

import (
	"fmt"
)

type StaffPosition struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

type Staff struct {
	ID             int           `json:"id"`
	Name           string        `json:"name"`
	Specialization string        `json:"specialization"`
	Position       StaffPosition `json:"position"`
	Avatar         string        `json:"avatar"`
	AvatarBig      string        `json:"avatar_big"`
	ShowRating     int           `json:"show_rating"`
	Rating         float32       `json:"rating"`
	VotesCount     int           `json:"votes_count"`
	CommentsCount  int           `json:"comments_count"`
}

func (c *YClients) StaffAll(companyID int) ([]*Staff, error) {
	resp := make([]*Staff, 0)
	if err := c.SendRequest(fmt.Sprintf("/api/v1/company/%d/staff", companyID), "GET", nil, nil, &resp, nil); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *YClients) StaffByID(companyID, staffID int) (*Staff, error) {
	resp := &Staff{}
	if err := c.SendRequest(fmt.Sprintf("%s/company/%d/staff/%d", apiVersionEndpoint, companyID, staffID), "GET", nil, nil, resp, nil); err != nil {
		return nil, err
	}
	return resp, nil
}
