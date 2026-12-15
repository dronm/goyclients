//go:build yclients_jwt

package goyclients

import (
	"os"
	"strconv"
	"testing"
	"time"
)

// Explicitly opt in to read-only checks. Never log a token or response body.
func TestJWTLive(t *testing.T) {
	for _, name := range []string{"YCLIENTS_PARTNER_JWT", "YCLIENTS_APPLICATION_JWT"} {
		t.Run(name, func(t *testing.T) {
			token := os.Getenv(name)
			if token == "" {
				t.Skip("JWT not configured")
			}
			id, err := strconv.ParseInt(os.Getenv("COMPANY_ID"), 10, 64)
			if err != nil || id <= 0 {
				t.Fatal("set COMPANY_ID to a positive branch ID")
			}
			c := jwtClient(t, token, nil)
			if name == "YCLIENTS_PARTNER_JWT" {
				_, err = c.NewAvailabilityAPI(id).Services(t.Context(), nil, 0, time.Time{})
			} else {
				_, err = c.NewRecordAPI(id).GetContext(t.Context(), &RecordFilter{Count: 1})
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
