package goyclients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// Result retains transport information even on failure. Only use Data on success.
type Result[T any] struct {
	ResponseInfo
	Data T
}

func call[T any](ctx context.Context, c *YClients, company int64, mode requestMode, method, path string, q url.Values, body any) (r Result[T], err error) {
	if company <= 0 || c == nil || (!mode.online && c.jwtStore() == nil && c.User.UserToken == "") {
		return r, errors.New("company and appropriate YClients authorization required")
	}
	mode.info = &r.ResponseInfo
	var out any = &r.Data
	if mode.cancel || (mode.online && method == "POST") {
		out = nil
	}
	err = c.sendContext(ctx, apiVersionEndpoint+"/"+path, method, q, body, out, nil, mode)
	return
}

type AvailabilityAPI struct {
	client    *YClients
	companyID int64
}

func (c *YClients) NewAvailabilityAPI(company int64) *AvailabilityAPI {
	return &AvailabilityAPI{c, company}
}

type BookService struct {
	ID           int64    `json:"id"`
	Title        string   `json:"title"`
	CategoryID   int64    `json:"category_id"`
	PriceMin     *float64 `json:"price_min"`
	PriceMax     *float64 `json:"price_max"`
	Price        *float64 `json:"price"`
	Active       *int     `json:"active"`
	SeanceLength *int64   `json:"seance_length"`
}
type BookCatalog struct {
	Services   []BookService   `json:"services"`
	Categories json.RawMessage `json:"categories"`
}
type BookStaff struct {
	ID       json.Number `json:"id"`
	Name     string      `json:"name"`
	Bookable *bool       `json:"bookable"`
}
type BookDates struct {
	WorkingDates []string        `json:"working_dates"`
	BookingDates []string        `json:"booking_dates"`
	WorkingDays  json.RawMessage `json:"working_days"`
	BookingDays  json.RawMessage `json:"booking_days"`
}
type BookSlot struct {
	Time         string   `json:"time"`
	DateTime     SlotTime `json:"datetime"`
	SeanceLength *int64   `json:"seance_length"`
}

// SlotTime keeps ISO offsets. Numeric samples in the reference are Unix seconds.
type SlotTime struct{ time.Time }

func (t *SlotTime) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		for _, layout := range []string{time.RFC3339, formatDateTime1} {
			if at, e := time.Parse(layout, s); e == nil {
				t.Time = at
				return nil
			}
		}
	} else if n, e := strconv.ParseInt(string(b), 10, 64); e == nil {
		t.Time = time.Unix(n, 0).UTC()
		return nil
	}
	return errors.New("invalid slot datetime")
}

type DateFilter struct{ Date, From, To string }
type AppointmentCheck struct {
	ID       int64     `json:"id"`
	Services []int64   `json:"services,omitempty"`
	StaffID  int64     `json:"staff_id"`
	DateTime time.Time `json:"datetime"`
}

var errBooking = errors.New("invalid YClients booking parameters")

func onlineGet[T any](ctx context.Context, a *AvailabilityAPI, path string, ids []int64, staff int64, at time.Time, q url.Values) (Result[T], error) {
	if staff < 0 {
		return Result[T]{}, errBooking
	}
	for _, id := range ids {
		if id <= 0 {
			return Result[T]{}, errBooking
		}
		q.Add("service_ids[]", strconv.FormatInt(id, 10))
	}
	if staff > 0 {
		q.Set("staff_id", strconv.FormatInt(staff, 10))
	}
	if !at.IsZero() {
		q.Set("datetime", at.Format(time.RFC3339Nano))
	}
	return call[T](ctx, a.client, a.companyID, requestMode{online: true}, "GET", path, q, nil)
}
func (a *AvailabilityAPI) Services(ctx context.Context, ids []int64, staff int64, at time.Time) (Result[BookCatalog], error) {
	r, e := onlineGet[BookCatalog](ctx, a, fmt.Sprintf("book_services/%d", a.companyID), ids, staff, at, url.Values{})
	if e == nil {
		for _, s := range r.Data.Services {
			if s.ID <= 0 {
				return r, errIdentifier
			}
		}
	}
	return r, e
}
func (a *AvailabilityAPI) Staff(ctx context.Context, ids []int64, at time.Time) (Result[[]BookStaff], error) {
	r, e := onlineGet[[]BookStaff](ctx, a, fmt.Sprintf("book_staff/%d", a.companyID), ids, 0, at, url.Values{})
	if e == nil {
		for _, s := range r.Data {
			if id, err := s.ID.Int64(); err != nil || id <= 0 {
				return r, errIdentifier
			}
		}
	}
	return r, e
}
func (a *AvailabilityAPI) Dates(ctx context.Context, ids []int64, staff int64, f DateFilter) (Result[BookDates], error) {
	if (f.From == "") != (f.To == "") || f.From > f.To {
		return Result[BookDates]{}, errBooking
	}
	q := url.Values{}
	for k, v := range map[string]string{"date": f.Date, "date_from": f.From, "date_to": f.To} {
		if v != "" {
			if _, e := time.Parse(time.DateOnly, v); e != nil {
				return Result[BookDates]{}, errBooking
			}
			q.Set(k, v)
		}
	}
	return onlineGet[BookDates](ctx, a, fmt.Sprintf("book_dates/%d", a.companyID), ids, staff, time.Time{}, q)
}
func (a *AvailabilityAPI) Times(ctx context.Context, ids []int64, staff int64, date string) (Result[[]BookSlot], error) {
	if _, e := time.Parse(time.DateOnly, date); e != nil || staff < 0 {
		return Result[[]BookSlot]{}, errBooking
	}
	r, e := onlineGet[[]BookSlot](ctx, a, fmt.Sprintf("book_times/%d/%d/%s", a.companyID, staff, date), ids, 0, time.Time{}, url.Values{})
	if e == nil {
		for _, s := range r.Data {
			if s.DateTime.IsZero() {
				return r, errors.New("missing slot datetime")
			}
		}
	}
	return r, e
}
func (a *AvailabilityAPI) Check(ctx context.Context, items []AppointmentCheck) (Result[struct{}], error) {
	if len(items) == 0 {
		return Result[struct{}]{}, errBooking
	}
	for _, v := range items {
		if v.StaffID < 0 || v.DateTime.IsZero() {
			return Result[struct{}]{}, errBooking
		}
		for _, id := range v.Services {
			if id <= 0 {
				return Result[struct{}]{}, errBooking
			}
		}
	}
	return call[struct{}](ctx, a.client, a.companyID, requestMode{online: true, readOnly: true}, "POST", fmt.Sprintf("book_check/%d", a.companyID), nil, map[string]any{"appointments": items})
}
