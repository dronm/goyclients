//go:build yclients_catalogs

package goyclients

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
)

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		_ = os.Setenv(key, value)
	}

	return scanner.Err()
}

func TestIntegration_Catalogs(t *testing.T) {
	if err := loadDotEnv(".env"); err != nil && !os.IsNotExist(err) {
		t.Fatalf("loadDotEnv():%v\n", err)
	}

	partnerToken := strings.TrimSpace(os.Getenv("YCLIENTS_PARTNER_TOKEN"))
	login := os.Getenv("LOGIN")
	password := os.Getenv("PASSWORD")
	if partnerToken == "" || login == "" || password == "" {
		t.Fatal("export YCLIENTS_PARTNER_TOKEN, LOGIN, and PASSWORD before running this test")
	}
	companyID, err := strconv.ParseInt(strings.TrimSpace(os.Getenv("COMPANY_ID")), 10, 64)
	if err != nil || companyID <= 0 {
		t.Fatal("COMPANY_ID must be a positive integer")
	}

	client := NewYClients(partnerToken, nil)
	auth := Auth{Login: login, Password: password}
	if err := client.SendRequestContext(t.Context(), authEndpoint, http.MethodPost, nil, auth, &client.User, nil); err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) {
			t.Fatalf("YCLIENTS sign-in failed (HTTP %d)", apiErr.StatusCode)
		}
		t.Fatalf("YCLIENTS sign-in failed: %v", err)
	}
	if client.User.UserToken == "" {
		t.Fatal("YCLIENTS sign-in returned no user token")
	}

	t.Run("Accounts", func(t *testing.T) {
		accounts, err := client.AccountsContext(t.Context(), companyID)
		if err != nil {
			t.Fatal(err)
		}
		logYClientsCatalog(t, accounts)
	})

	t.Run("Storages", func(t *testing.T) {
		var storages []json.RawMessage
		endpoint := fmt.Sprintf("%s/storages/%d", apiVersionEndpoint, companyID)
		if err := client.SendRequestContext(t.Context(), endpoint, http.MethodGet, nil, nil, &storages, nil); err != nil {
			t.Fatalf("GET %s: %v", endpoint, err)
		}
		logYClientsCatalog(t, storages)
	})

	t.Run("IncomeCategories", func(t *testing.T) {
		const incomeType = 7
		type paymentItem struct {
			ID    int64  `json:"id"`
			Title string `json:"title"`
			Type  int    `json:"type"`
		}
		var items []paymentItem
		endpoint := fmt.Sprintf("%s/references/expenses/%d", apiVersionEndpoint, companyID)
		if err := client.SendRequestContext(t.Context(), endpoint, http.MethodGet, nil, nil, &items, nil); err != nil {
			t.Fatalf("GET %s: %v", endpoint, err)
		}
		income := make([]paymentItem, 0, len(items))
		for _, item := range items {
			if item.Type == incomeType {
				income = append(income, item)
			}
		}
		logYClientsCatalog(t, income)
	})
}

func logYClientsCatalog(t *testing.T, data any) {
	t.Helper()
	encoded, err := json.MarshalIndent(data, "", "\t")
	if err != nil {
		t.Fatalf("format catalog: %v", err)
	}
	t.Logf("\n%s", encoded)
}
