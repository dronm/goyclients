package goyclients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"time"
)

var errIdentifier = errors.New("missing or inconsistent YClients identifier")

// ClientSnapshot retains requested fields even when provider types vary by projection.
type ClientSnapshot struct {
	ID             int64           `json:"id"`
	Name           string          `json:"name"`
	Surname        string          `json:"surname"`
	Phone          string          `json:"phone"`
	Email          string          `json:"email"`
	LastChangeDate string          `json:"last_change_date"`
	Raw            json.RawMessage `json:"-"`
}

func (c *ClientSnapshot) UnmarshalJSON(b []byte) error {
	type plain ClientSnapshot
	wire := struct {
		*plain
		Phone json.RawMessage `json:"phone"`
	}{plain: (*plain)(c)}
	if err := json.Unmarshal(b, &wire); err != nil {
		return err
	}
	if len(wire.Phone) > 0 {
		if err := json.Unmarshal(wire.Phone, &c.Phone); err != nil {
			var number json.Number
			if e := json.Unmarshal(wire.Phone, &number); e != nil {
				return e
			}
			c.Phone = number.String()
		}
	}
	c.Raw = slices.Clone(b)
	return nil
}

func (a *ClientAPI) GetContext(ctx context.Context, f ClientFilter) (Result[[]ClientSnapshot], error) {
	if !slices.Contains(f.Fields, ClientFieldID) {
		f.Fields = append(slices.Clone(f.Fields), ClientFieldID)
	}
	r, e := call[[]ClientSnapshot](ctx, a.client, a.companyID, requestMode{readOnly: true}, "POST", fmt.Sprintf("company/%d/clients/search", a.companyID), nil, f)
	if e == nil {
		for _, v := range r.Data {
			if v.ID <= 0 {
				return r, errIdentifier
			}
		}
	}
	return r, e
}
func (a *ClientAPI) GetByIDContext(ctx context.Context, id int64) (Result[ClientSnapshot], error) {
	if id <= 0 {
		return Result[ClientSnapshot]{}, errBooking
	}
	r, e := call[ClientSnapshot](ctx, a.client, a.companyID, requestMode{}, "GET", fmt.Sprintf("client/%d/%d", a.companyID, id), nil, nil)
	if e == nil && r.Data.ID != id {
		return r, errIdentifier
	}
	return r, e
}

// AddContext explicitly creates a contact. It never searches or merges by phone.
func (a *ClientAPI) AddContext(ctx context.Context, v CreateRecordClient) (Result[ClientSnapshot], error) {
	if v.Name == "" || v.Phone == "" {
		return Result[ClientSnapshot]{}, errBooking
	}
	r, e := call[ClientSnapshot](ctx, a.client, a.companyID, requestMode{}, "POST", fmt.Sprintf("clients/%d", a.companyID), nil, v)
	if e == nil && r.Data.ID <= 0 {
		return r, &OutcomeUnknownError{Cause: errIdentifier}
	}
	return r, e
}

// RecordSnapshot shadows the legacy integer visit_id because the provider also sends strings.
type RecordSnapshot struct {
	Record
	VisitID json.Number     `json:"visit_id"`
	Client  *ClientSnapshot `json:"client"`
	Raw     json.RawMessage `json:"-"`
}

func (r *RecordSnapshot) UnmarshalJSON(b []byte) error {
	type plain RecordSnapshot
	if err := json.Unmarshal(b, (*plain)(r)); err != nil {
		return err
	}
	r.Raw = slices.Clone(b)
	return nil
}
func (r RecordSnapshot) matches(company, id int64) bool {
	return r.ID > 0 && (id == 0 || int64(r.ID) == id) && (r.CompanyID == 0 || int64(r.CompanyID) == company)
}
func (a *RecordAPI) GetContext(ctx context.Context, f *RecordFilter) (Result[[]RecordSnapshot], error) {
	if f == nil {
		f = &RecordFilter{}
	}
	q := f.ToURLValues()
	if f.WithDeleted != nil {
		if *f.WithDeleted {
			q.Set("with_deleted", "1")
		} else {
			q.Set("with_deleted", "0")
		}
	}
	r, e := call[[]RecordSnapshot](ctx, a.client, a.companyID, requestMode{}, "GET", fmt.Sprintf("records/%d", a.companyID), q, nil)
	if e == nil {
		for _, v := range r.Data {
			if !v.matches(a.companyID, 0) {
				return r, errIdentifier
			}
		}
	}
	return r, e
}
func (a *RecordAPI) path(id int64) string { return fmt.Sprintf("record/%d/%d", a.companyID, id) }
func (a *RecordAPI) GetByIDContext(ctx context.Context, id int64) (Result[RecordSnapshot], error) {
	if id <= 0 {
		return Result[RecordSnapshot]{}, errBooking
	}
	r, e := call[RecordSnapshot](ctx, a.client, a.companyID, requestMode{}, "GET", a.path(id), nil, nil)
	if e == nil && !r.Data.matches(a.companyID, id) {
		return r, errIdentifier
	}
	return r, e
}

// CreateWithOptionsContext creates one individual record. Always send the caller's busy policy.
func (a *RecordAPI) CreateWithOptionsContext(ctx context.Context, v CreateRecord, o *CreateRecordOptions) (Result[[]RecordSnapshot], error) {
	if v.EventID != 0 || v.StaffID <= 0 || len(v.Services) == 0 || v.Client == nil || v.SeanceLength <= 0 || time.Time(v.DateTime).IsZero() {
		return Result[[]RecordSnapshot]{}, errBooking
	}
	for _, s := range v.Services {
		if s.ID <= 0 {
			return Result[[]RecordSnapshot]{}, errBooking
		}
	}
	r, e := call[[]RecordSnapshot](ctx, a.client, a.companyID, requestMode{}, "POST", fmt.Sprintf("records/%d", a.companyID), o.ToURLValues(), recordPayload(v, true))
	if e == nil && (len(r.Data) != 1 || !r.Data[0].matches(a.companyID, 0) || r.Data[0].Deleted) {
		return r, &OutcomeUnknownError{Cause: errIdentifier}
	}
	return r, e
}
func (a *RecordAPI) UpdateWithOptionsContext(ctx context.Context, id int64, v UpdateRecord, o *RecordUpdateOptions) (Result[RecordSnapshot], error) {
	if id <= 0 || v.StaffID < 0 || v.SeanceLength < 0 {
		return Result[RecordSnapshot]{}, errBooking
	}
	if v.DateTime != "" {
		if _, e := time.Parse(time.RFC3339, v.DateTime); e != nil {
			return Result[RecordSnapshot]{}, errBooking
		}
	}
	for _, s := range v.Services {
		if s.ID <= 0 {
			return Result[RecordSnapshot]{}, errBooking
		}
	}
	body := struct {
		UpdateRecord
		SaveIfBusy bool `json:"save_if_busy"`
	}{v, v.SaveIfBusy}
	r, e := call[RecordSnapshot](ctx, a.client, a.companyID, requestMode{}, "PUT", a.path(id), o.ToURLValues(), body)
	if e == nil && (!r.Data.matches(a.companyID, id) || r.Data.Deleted) {
		return r, &OutcomeUnknownError{Cause: errIdentifier}
	}
	return r, e
}

// RescheduleContext sends only datetime and the busy policy. Re-read to verify provider state.
func (a *RecordAPI) RescheduleContext(ctx context.Context, id int64, at time.Time) (Result[RecordSnapshot], error) {
	if at.IsZero() {
		return Result[RecordSnapshot]{}, errBooking
	}
	return a.UpdateWithOptionsContext(ctx, id, UpdateRecord{DateTime: at.Format(time.RFC3339Nano)}, nil)
}
func (a *RecordAPI) DeleteContext(ctx context.Context, id int64) (ResponseInfo, error) {
	if id <= 0 {
		return ResponseInfo{}, errBooking
	}
	r, e := call[struct{}](ctx, a.client, a.companyID, requestMode{cancel: true}, "DELETE", a.path(id), url.Values{}, nil)
	return r.ResponseInfo, e
}
