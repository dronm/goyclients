package goyclients

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestBookingWire(t *testing.T) { testBookingWire(t, "") }

func TestJWTBookingWire(t *testing.T) { testBookingWire(t, testJWT(time.Now().Add(time.Hour))) }

func testBookingWire(t *testing.T, token string) {
	ctx := t.Context()
	at, _ := time.Parse(time.RFC3339, "2026-11-03T23:45:00+05:00")
	ids := []int64{17, 18}
	const services = "service_ids%5B%5D=17&service_ids%5B%5D=18"
	const stamp = "datetime=2026-11-03T23%3A45%3A00%2B05%3A00"
	const meta = `{"total_count":2}`
	for _, tc := range []struct {
		name, request, data string
		fields              []string
	}{
		{"services", "GET book_services/7?" + stamp + "&" + services + "&staff_id=9", `{"services":[{"id":17,"price_min":0,"price_max":350,"active":0}]}`, nil},
		{"staff", "GET book_staff/7?" + stamp + "&" + services, `[{"id":"9","bookable":false}]`, nil},
		{"dates", "GET book_dates/7?date_from=2026-11-03&date_to=2026-11-04&" + services + "&staff_id=9", `{"working_dates":["2026-11-03"],"booking_dates":[]}`, nil},
		{"slots", "GET book_times/7/9/2026-11-03?" + services, `[{"datetime":"2026-11-03T23:45:00+05:00","seance_length":2700},{"datetime":1443513600}]`, nil},
		{"empty", "GET book_times/7/9/2026-11-03?" + services, `[]`, nil},
		{"check", "POST book_check/7", `null`, []string{`"appointments":[{"id":1,"services":[17,18],"staff_id":9,"datetime":"2026-11-03T23:45:00+05:00"}]`}},
		{"search", "POST company/7/clients/search", `[{"id":1,"phone":"123"},{"id":2,"phone":123}]`, []string{`"page":2`, `"fields":["phone","id"]`}},
		{"client", "GET client/7/1", `{"id":1}`, nil},
		{"add", "POST clients/7", `{"id":2}`, []string{`"phone":"123"`}},
		{"list", "GET records/7?count=1&page=2&with_deleted=1", `[{"id":8,"visit_id":"123","deleted":true,"api_id":"ref","last_change_date":"stamp"}]`, nil},
		{"detail", "GET record/7/8", `{"id":8,"visit_id":123}`, nil},
		{"create", "POST records/7?include_consumables=1", `[{"id":8,"visit_id":"123"}]`, []string{`"datetime":"2026-11-03T23:45:00+05:00"`, `"save_if_busy":false`, `"sms_remain_hours":0`, `"email_remain_hours":0`, `"seance_length":2700`, `"services":[{"id":17},{"id":18}]`}},
		{"move", "PUT record/7/8", `{"id":8}`, nil},
		{"update", "PUT record/7/8?include_finance_transactions=1", `{"id":8}`, []string{`"save_if_busy":false`, `"sms_remain_hours":0`}},
		{"cancel", "DELETE record/7/8", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			c := NewYClients("p", contextDoer(func(r *http.Request) (*http.Response, error) {
				calls++
				auth := "Bearer p, User u"
				if strings.Contains(tc.request, " book_") {
					auth = "Bearer p"
				}
				if token != "" {
					auth = "Bearer " + token
				}
				if r.Method+" "+strings.TrimPrefix(r.URL.RequestURI(), "/api/v1/") != tc.request || !strings.HasPrefix(r.URL.Path, "/api/v1/") || r.Header.Get("Authorization") != auth || r.Header.Get("Accept") != apiVersion || r.Header.Get("Content-Type") != "application/json" {
					t.Fatal("wrong request", r.URL)
				}
				if r.Body != nil {
					b, _ := io.ReadAll(r.Body)
					for _, field := range tc.fields {
						if !strings.Contains(string(b), field) {
							t.Fatal("missing", field)
						}
					}
					if tc.name == "move" && string(b) != `{"datetime":"2026-11-03T23:45:00+05:00","save_if_busy":false}` {
						t.Fatal("unexpected move fields")
					}
				}
				if tc.name == "cancel" {
					return &http.Response{StatusCode: 204}, nil
				}
				return contextResponse(200, `{"success":true,"data":`+tc.data+`,"meta":`+meta+`}`), nil
			}))
			if token == "" {
				c.User.UserToken = "u"
			} else {
				c = jwtClient(t, token, c.HTTPClient)
			}
			a, cl, rec := c.NewAvailabilityAPI(7), c.NewClientAPI(7), c.NewRecordAPI(7)
			var err error
			switch tc.name {
			case "services":
				v, e := a.Services(ctx, ids, 9, at)
				if e != nil || *v.Data.Services[0].PriceMin != 0 || v.Data.Services[0].SeanceLength != nil {
					t.Fatal(e)
				}
			case "staff":
				v, e := a.Staff(ctx, ids, at)
				if e != nil || *v.Data[0].Bookable {
					t.Fatal(e)
				}
			case "dates":
				v, e := a.Dates(ctx, ids, 9, DateFilter{From: "2026-11-03", To: "2026-11-04"})
				if e != nil || len(v.Data.WorkingDates) != 1 || len(v.Data.BookingDates) != 0 {
					t.Fatal(e)
				}
			case "slots", "empty":
				v, e := a.Times(ctx, ids, 9, "2026-11-03")
				if e != nil {
					t.Fatal(e)
				}
				if tc.name == "empty" {
					if len(v.Data) != 0 {
						t.Fatal("invented slot")
					}
				} else if v.Data[0].DateTime.Add(time.Duration(*v.Data[0].SeanceLength)*time.Second).Format(time.RFC3339) != "2026-11-04T00:30:00+05:00" || v.Data[1].DateTime.Unix() != 1443513600 {
					t.Fatal("slot changed")
				}
			case "check":
				_, err = a.Check(ctx, []AppointmentCheck{{1, ids, 9, at}})
			case "search":
				v, e := cl.GetContext(ctx, ClientFilter{Page: 2, Fields: []ClientField{"phone"}})
				if e != nil || len(v.Data) != 2 || v.Data[1].Phone != "123" || v.Data[0].ID == v.Data[1].ID || string(v.Meta) != meta {
					t.Fatal(e)
				}
			case "client":
				_, err = cl.GetByIDContext(ctx, 1)
			case "add":
				_, err = cl.AddContext(ctx, CreateRecordClient{Name: "Test", Phone: "123"})
			case "list":
				yes := true
				v, e := rec.GetContext(ctx, &RecordFilter{Page: 2, Count: 1, WithDeleted: &yes})
				if e != nil || !v.Data[0].Deleted || v.Data[0].APIID != "ref" || v.Data[0].LastChangeDate != "stamp" || string(v.Meta) != meta {
					t.Fatal(e)
				}
			case "detail":
				_, err = rec.GetByIDContext(ctx, 8)
			case "create":
				v := createRecordFixture()
				v.Services = append(v.Services, CreateRecordService{ID: 18})
				v.SeanceLength = 2700
				v.DateTime = APIDate(at)
				v.SMSRemainHours = new(float64)
				v.EmailRemainHours = new(float64)
				_, err = rec.CreateWithOptionsContext(ctx, v, &CreateRecordOptions{IncludeConsumables: 1})
			case "move":
				_, err = rec.RescheduleContext(ctx, 8, at)
			case "update":
				_, err = rec.UpdateWithOptionsContext(ctx, 8, UpdateRecord{SMSRemainHours: new(float64)}, &RecordUpdateOptions{IncludeFinanceTransactions: 1})
			case "cancel":
				_, err = rec.DeleteContext(ctx, 8)
			}
			if err != nil || calls != 1 {
				t.Fatal(err, calls)
			}
		})
	}
}

func TestBookingFailure(t *testing.T) {
	for _, tc := range []struct {
		op      string
		status  int
		body    string
		unknown bool
	}{
		{"search", 0, "", false}, {"check", 0, "", false}, {"write", 0, "", true},
		{"write", 401, "", false}, {"write", 403, "", false}, {"write", 429, "", false}, {"write", 422, `{"meta":{"message":"busy private"}}`, false},
		{"write", 200, `{"success":true,"data":[]}`, true}, {"write", 201, `{"success":true,"data":[{"id":0}]}`, true}, {"write", 200, "{", true},
		{"update", 201, `{"success":true,"data":{"id":3}}`, true}, {"cancel", 200, "", true}, {"cancel", 202, `{"success":true}`, true},
	} {
		t.Run(tc.op+http.StatusText(tc.status), func(t *testing.T) {
			calls := 0
			c := NewYClients("p", contextDoer(func(r *http.Request) (*http.Response, error) {
				calls++
				if tc.status == 0 {
					return nil, context.DeadlineExceeded
				}
				resp := contextResponse(tc.status, tc.body)
				resp.Header.Set("Retry-After", "30")
				return resp, nil
			}))
			c.User.UserToken = "u"
			ctx := t.Context()
			a := c.NewRecordAPI(7)
			var err error
			switch tc.op {
			case "search":
				_, err = c.NewClientAPI(7).GetContext(ctx, ClientFilter{})
			case "check":
				_, err = c.NewAvailabilityAPI(7).Check(ctx, []AppointmentCheck{{ID: 1, DateTime: time.Now()}})
			case "cancel":
				_, err = a.DeleteContext(ctx, 8)
			case "update":
				_, err = a.RescheduleContext(ctx, 8, time.Now())
			default:
				var r Result[[]RecordSnapshot]
				r, err = a.CreateWithOptionsContext(ctx, createRecordFixture(), nil)
				if tc.status != 0 && (r.StatusCode != tc.status || r.RetryAfter != "30") {
					t.Fatal("missing status")
				}
			}
			if calls != 1 || err == nil || IsOutcomeUnknown(err) != tc.unknown || strings.Contains(err.Error(), "private") {
				t.Fatal(err, calls)
			}
			if tc.status == 0 && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatal(err)
			}
			var api *APIError
			if tc.status >= 400 && (!errors.As(err, &api) || api.StatusCode != tc.status) {
				t.Fatal(err)
			}
		})
	}
}
func TestBookingOrigins(t *testing.T) {
	for _, bad := range []string{"http://host", "https://user@host", "https://host/path", "https://host?x", "https://host#x", "https://host:99999"} {
		if _, e := NewYClientsWithBaseURL("", nil, bad); e == nil {
			t.Fatal("unsafe origin")
		}
	}
	type hostKey struct{}
	shared := &http.Client{Transport: contextRoundTripper(func(r *http.Request) (*http.Response, error) {
		if r.Context().Value(hostKey{}) != r.URL.Host {
			t.Error("crossed hosts")
		}
		return contextResponse(200, `{"success":true,"data":[]}`), nil
	})}
	for _, host := range []string{"one.test", "two.test"} {
		t.Run(host, func(t *testing.T) {
			t.Parallel()
			c, e := NewYClientsWithBaseURL("p", shared, "https://"+host)
			if e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithCancel(context.WithValue(t.Context(), hostKey{}, host))
			defer cancel()
			a := c.NewAvailabilityAPI(7)
			if _, e = a.Staff(ctx, nil, time.Time{}); e != nil {
				t.Fatal(e)
			}
			cancel()
			if _, e = a.Staff(ctx, nil, time.Time{}); !errors.Is(e, context.Canceled) {
				t.Fatal(e)
			}
		})
	}
}
