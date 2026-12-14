package goyclients_test

import (
	"context"
	"errors"
	"time"

	yc "github.com/dronm/goyclients"
)

// bookIndividual assumes the contact is unambiguous and the caller has selected
// the exact instant. It never substitutes the next available slot.
func bookIndividual(ctx context.Context, c *yc.YClients, company, staff int64, at time.Time, contact yc.CreateRecordClient, ref string) (yc.RecordSnapshot, error) {
	var zero yc.RecordSnapshot
	if ref == "" || staff <= 0 {
		return zero, errors.New("reference and staff required")
	}
	online := c.NewAvailabilityAPI(company)
	ids := []int64{17, 18}
	slots, err := online.Times(ctx, ids, staff, at.Format(time.DateOnly))
	if err != nil {
		return zero, err
	}
	for _, slot := range slots.Data {
		if !slot.DateTime.Equal(at) || slot.SeanceLength == nil || *slot.SeanceLength <= 0 {
			continue
		}
		_, err = online.Check(ctx, []yc.AppointmentCheck{{ID: 1, StaffID: staff, Services: ids, DateTime: at}})
		if err != nil {
			return zero, err
		}
		result, err := c.NewRecordAPI(company).CreateWithOptionsContext(ctx, yc.CreateRecord{
			StaffID: staff, Client: &contact, APIID: ref, DateTime: yc.APIDate(at),
			Services:     []yc.CreateRecordService{{ID: 17}, {ID: 18}},
			SeanceLength: *slot.SeanceLength, SaveIfBusy: false,
		}, nil)
		if err != nil {
			return zero, err
		}
		return result.Data[0], nil
	}
	return zero, errors.New("requested slot unavailable or duration missing")
}

// Run separately with a fresh deadline after IsOutcomeUnknown. Keep every
// candidate for comparison. Even an empty list does not authorize another POST.
func recoveryCandidates(ctx context.Context, c *yc.YClients, company, staff int64, day time.Time, ref string) ([]yc.RecordSnapshot, error) {
	if ref == "" {
		return nil, errors.New("reference required")
	}
	include := true
	var matches []yc.RecordSnapshot
	for page := 1; page <= 100; page++ {
		rows, err := c.NewRecordAPI(company).GetContext(ctx, &yc.RecordFilter{
			StaffID: staff, StartDate: yc.APIDate(day), EndDate: yc.APIDate(day),
			WithDeleted: &include, Page: page, Count: 50,
		})
		if err != nil {
			return nil, err
		}
		if len(rows.Data) == 0 {
			return matches, nil
		}
		for _, rec := range rows.Data {
			if rec.APIID == ref {
				matches = append(matches, rec)
			}
		}
	}
	return nil, errors.New("recovery scan incomplete")
}
