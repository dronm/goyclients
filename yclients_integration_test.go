package goyclients

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

var (
	testClient *YClients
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

func TestMain(m *testing.M) {
	if err := loadDotEnv(".env"); err != nil {
		fmt.Printf("loadDotEnv():%v\n", err)
		os.Exit(m.Run())
	}

	partnerToken := os.Getenv("YCLIENTS_PARTNER_TOKEN")
	if partnerToken == "" {
		os.Exit(m.Run())
	}

	IsDebug = true
	testClient = NewYClients(
		partnerToken,
		&http.Client{Timeout: 10 * time.Second},
	)

	login := os.Getenv("LOGIN")
	if login == "" {
		fmt.Printf("LOGIN not set in .env\n")
		os.Exit(m.Run())
	}
	password := os.Getenv("PASSWORD")
	if password == "" {
		fmt.Printf("PASSWORD not set in .env\n")
		os.Exit(m.Run())
	}

	auth := Auth{Login: login, Password: password}
	err := testClient.Auth(&auth)
	if err != nil {
		fmt.Printf("auth():%v\n", err)
		os.Exit(m.Run())
	}

	if testClient.User.UserToken == "" {
		fmt.Printf("user token not received\n")
		os.Exit(m.Run())
	}

	os.Exit(m.Run())
}

func TestIntegration_MyCompanies(t *testing.T) {
	companyAPI := testClient.NewCompanyAPI()

	filter := CompanyFilter{My: 1}
	companies, err := companyAPI.GetList(&filter)
	if err != nil {
		t.Fatalf("real API error: %v", err)
	}

	if len(companies) == 0 {
		t.Fatal("expected at least one my company")
	}

	t.Logf("received %d my companies", len(companies))
	t.Logf("companies:%v", companies)
}

func TestIntegration_CompaniesList(t *testing.T) {
	companyAPI := testClient.NewCompanyAPI()

	companies, err := companyAPI.GetList(nil)
	if err != nil {
		t.Fatalf("real API error: %v", err)
	}

	if len(companies) == 0 {
		t.Fatal("expected at least one company")
	}

	t.Logf("received %d companies", len(companies))
}

func TestIntegration_City(t *testing.T) {
	data, err := testClient.Cities(nil)
	if err != nil {
		t.Fatalf("real API error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("expected at least one city")
	}

	t.Logf("received %d cities", len(data))
}

func TestIntegration_StaffAll(t *testing.T) {
	compIDStr := os.Getenv("COMPANY_ID")
	compID, err := strconv.Atoi(compIDStr)
	if err != nil {
		t.Fatalf("can not convert compony ID to int")
	}
	data, err := testClient.StaffAll(compID)
	if err != nil {
		t.Fatalf("real API error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("expected at least one staff person")
	}

	t.Logf("received %d staff", len(data))
}

func TestIntegration_StaffOne(t *testing.T) {
	compIDStr := os.Getenv("COMPANY_ID")
	compID, err := strconv.Atoi(compIDStr)
	if err != nil {
		t.Fatalf("can not convert compony ID to int")
	}
	staffIDStr := os.Getenv("STAFF_ID")
	staffID, err := strconv.Atoi(staffIDStr)
	if err != nil {
		t.Fatalf("can not convert staff ID to int")
	}
	data, err := testClient.StaffByID(compID, staffID)
	if err != nil {
		t.Fatalf("real API error: %v", err)
	}

	if data == nil {
		t.Fatal("expected person data, got none")
	}
}

func TestIntegration_FinTransaction(t *testing.T) {
	compIDStr := os.Getenv("COMPANY_ID")
	compID, err := strconv.Atoi(compIDStr)
	if err != nil {
		t.Fatalf("can not convert compony ID to int")
	}

	data, err := testClient.Transactions(compID, nil)
	if err != nil {
		t.Fatalf("real API error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("expected at least one fin transaction, got none")
	}

	t.Logf("received %d transactions", len(data))
}

func TestIntegration_CompanyUsers(t *testing.T) {
	compIDStr := os.Getenv("COMPANY_ID")
	compID, err := strconv.Atoi(compIDStr)
	if err != nil {
		t.Fatalf("can not convert compony ID to int")
	}

	data, err := testClient.CompanyUsers(compID)
	if err != nil {
		t.Fatalf("real API error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("expected at least one user, got none")
	}

	t.Logf("received %d users", len(data))
}

func TestIntegration_GetServices(t *testing.T) {
	compIDStr := os.Getenv("COMPANY_ID")
	compID, err := strconv.Atoi(compIDStr)
	if err != nil {
		t.Fatalf("can not convert compony ID to int")
	}
	serviceAPI := testClient.NewServiceAPI(compID)
	data, err := serviceAPI.Get(nil, nil)
	if err != nil {
		t.Fatalf("real API error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("expected at least one record, got none")
	}

	t.Logf("received %d records", len(data))
}

func TestIntegration_GetServiceCategories(t *testing.T) {
	compIDStr := os.Getenv("COMPANY_ID")
	compID, err := strconv.Atoi(compIDStr)
	if err != nil {
		t.Fatalf("can not convert compony ID to int")
	}
	serviceAPI := testClient.NewServiceCategoryAPI(compID)
	data, err := serviceAPI.GetList(nil, nil)
	if err != nil {
		t.Fatalf("real API error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("expected at least one record, got none")
	}

	t.Logf("received %d records", len(data))
}

func TestIntegration_GetClients(t *testing.T) {
	compIDStr := os.Getenv("COMPANY_ID")
	compID, err := strconv.Atoi(compIDStr)
	if err != nil {
		t.Fatalf("can not convert compony ID to int")
	}
	api := testClient.NewClientAPI(compID)
	data, err := api.Get(ClientFilter{
		Page: 1,
		PageSize: 5,
		Fields: []string{"id", "name", "phone"},
		OrderBy: "name",
		OrderByDirection: "asc",
	})
	if err != nil {
		t.Fatalf("real API error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("expected at least one record, got none")
	}

	t.Logf("received %d records", len(data))
}

func TestIntegration_GetClientByID(t *testing.T) {
	compIDStr := os.Getenv("COMPANY_ID")
	compID, err := strconv.Atoi(compIDStr)
	if err != nil {
		t.Fatalf("can not convert compony ID to int")
	}

	clIDStr := os.Getenv("CLIENT_ID")
	clID, err := strconv.Atoi(clIDStr)
	if err != nil {
		t.Fatalf("can not convert client ID to int")
	}
	api := testClient.NewClientAPI(compID)
	data, err := api.GetByID(clID)
	if err != nil {
		t.Fatalf("real API error: %v", err)
	}

	if data == nil {
		t.Fatal("expected to return data, got none")
	}
}

func TestIntegration_GetRecords(t *testing.T) {
	compIDStr := os.Getenv("COMPANY_ID")
	compID, err := strconv.Atoi(compIDStr)
	if err != nil {
		t.Fatalf("can not convert compony ID to int")
	}

	clIDStr := os.Getenv("CLIENT_ID")
	clID, err := strconv.Atoi(clIDStr)
	if err != nil {
		t.Fatalf("can not convert client ID to int")
	}

	api := testClient.NewRecordAPI(compID)
	data, err := api.Get(&RecordFilter{ 
		Page: 1, 
		Count: 5, 
		ClientID: clID,
		// StartDate: APIDate(time.Now()),
	})
	// data, err := api.Get(nil)
	if err != nil {
		t.Fatalf("real API error: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("expected at least one record, got none")
	}

	t.Logf("received %d records", len(data))
}

func TestIntegration_GetVisit(t *testing.T) {
	compIDStr := os.Getenv("COMPANY_ID")
	compID, err := strconv.Atoi(compIDStr)
	if err != nil {
		t.Fatalf("can not convert compony ID to int")
	}

	vIDStr := os.Getenv("VISIT_ID")
	vID, err := strconv.Atoi(vIDStr)
	if err != nil {
		t.Fatalf("can not convert visit ID to int")
	}

	api := testClient.NewVisitAPI(compID)
	data, err := api.GetByID(vID)
	// data, err := api.Get(nil)
	if err != nil {
		t.Fatalf("real API error: %v", err)
	}

	if data == nil {
		t.Fatal("expected visit, got none")
	}
}
