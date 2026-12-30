package integration

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"sri-renuka-dairy-api/internal/modules/milk"
	"sri-renuka-dairy-api/tests/harness"
)

// End-to-end: supervisor (OPERATOR) writes operational data; admin dashboard APIs see the same farm truth.
func TestAPI_SupervisorWritesReflectInAdminDashboard(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")
	operatorToken := login(t, server.URL, "operator", "Operator123!")
	farmDate := milk.FarmToday().Format("2006-01-02")

	beforeLitres, beforeEntries := overviewMilkToday(t, server.URL, adminToken)

	status, body := postJSONBody(t, server.URL+"/api/v1/animals", adminToken, map[string]any{
		"animal_no":        "BUF-FLOW-99",
		"name":             "FlowCheck",
		"species":          "BUFFALO",
		"sex":              "FEMALE",
		"breed":            "Murrah",
		"life_stage":       "ADULT",
		"age_years":        3,
		"origin":           "BORN_HERE",
		"arrival_date":     farmDate,
		"shed_id":          "33333333-3333-3333-3333-333333333332",
		"milk_eligibility": "ELIGIBLE",
	})
	if status != http.StatusCreated {
		t.Fatalf("register animal status = %d body = %s", status, body)
	}
	var animal struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &animal); err != nil {
		t.Fatal(err)
	}

	startStatus, startBody := postJSONBody(t, server.URL+"/api/v1/milk-entries/starts", operatorToken, map[string]any{
		"animal_id": animal.Data.ID,
		"session":   "MORNING",
	})
	if startStatus != http.StatusCreated {
		t.Fatalf("operator start milk status = %d body = %s", startStatus, startBody)
	}

	addLitres := 8.25
	milkStatus, milkBody := postJSONBody(t, server.URL+"/api/v1/milk-entries", operatorToken, map[string]any{
		"animal_id":       animal.Data.ID,
		"session":         "MORNING",
		"quantity_litres": strconv.FormatFloat(addLitres, 'f', 3, 64),
		"fat_percent":     "6.50",
		"temperature_c":   "38.5",
	})
	if milkStatus != http.StatusCreated {
		t.Fatalf("operator milk status = %d body = %s", milkStatus, milkBody)
	}

	afterLitres, afterEntries := overviewMilkToday(t, server.URL, adminToken)
	if afterEntries != beforeEntries+1 {
		t.Fatalf("admin overview entries: before=%d after=%d", beforeEntries, afterEntries)
	}
	delta := afterLitres - beforeLitres
	if delta < addLitres-0.01 || delta > addLitres+0.01 {
		t.Fatalf("admin overview milk litres delta=%v want ~%v (before=%v after=%v)", delta, addLitres, beforeLitres, afterLitres)
	}

	listStatus, listBody := getJSONBody(t, server.URL+"/api/v1/milk-entries?farm_date="+farmDate+"&page_size=100", adminToken)
	if listStatus != http.StatusOK {
		t.Fatalf("admin list milk status = %d body = %s", listStatus, listBody)
	}

	// Feed: operator entry visible to admin analytics feed path (list endpoint).
	feedStatus, feedBody := postJSONBody(t, server.URL+"/api/v1/feed-entries", operatorToken, map[string]any{
		"animal_id":   animal.Data.ID,
		"session":     "MORNING",
		"feed_type":   "CONCENTRATE",
		"feed_name":   "Flow test ration",
		"quantity_kg": "2.5",
	})
	if feedStatus != http.StatusCreated {
		t.Fatalf("operator feed status = %d body = %s", feedStatus, feedBody)
	}
	feedListStatus, _ := getJSONBody(t, server.URL+"/api/v1/feed-entries?farm_date="+farmDate, adminToken)
	if feedListStatus != http.StatusOK {
		t.Fatalf("admin list feed status = %d", feedListStatus)
	}

	// Bill: operator submit → admin pending queue.
	billStatus, billResp := postJSONBody(t, server.URL+"/api/v1/bills", operatorToken, map[string]any{
		"vendor_name":  "Flow QA Vendor",
		"bill_date":    farmDate,
		"invoice_no":   "FLOW-INV-1",
		"category":     "FEED",
		"description":  "Supervisor flow test bill",
		"total_inr":    "1500.00",
		"paid_inr":     "0",
		"method":       "UPI",
		"receipt_ref":  "RCPT-FLOW-1",
	})
	if billStatus != http.StatusCreated {
		t.Fatalf("operator bill status = %d body = %s", billStatus, billResp)
	}
	var bill struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(billResp), &bill); err != nil {
		t.Fatal(err)
	}
	submitStatus, submitBody := postJSONBody(t, server.URL+"/api/v1/bills/"+bill.Data.ID+"/submit", operatorToken, map[string]any{})
	if submitStatus != http.StatusOK && submitStatus != http.StatusAccepted {
		t.Fatalf("operator submit bill status = %d body = %s", submitStatus, submitBody)
	}
	pendingStatus, pendingBody := getJSONBody(t, server.URL+"/api/v1/bills?status=SUBMITTED&page_size=50", adminToken)
	if pendingStatus != http.StatusOK {
		t.Fatalf("admin pending bills status = %d", pendingStatus)
	}
	if !containsSubstring(pendingBody, bill.Data.ID) {
		t.Fatalf("admin pending bills missing operator bill %s", bill.Data.ID)
	}

	analyticsStatus, analyticsBody := getJSONBody(t, server.URL+"/api/v1/reports/analytics?months=1", adminToken)
	if analyticsStatus != http.StatusOK {
		t.Fatalf("admin analytics status = %d body = %s", analyticsStatus, analyticsBody)
	}
	opAnalyticsStatus, _ := getJSONBody(t, server.URL+"/api/v1/reports/analytics?months=1", operatorToken)
	if opAnalyticsStatus != http.StatusOK {
		t.Fatalf("operator analytics status = %d", opAnalyticsStatus)
	}

	// Milk sales: operator can record; not rolled into financial_entries sales chart (separate table).
	saleStatus, saleBody := postJSONBody(t, server.URL+"/api/v1/milk-customers", operatorToken, map[string]any{
		"name": "Flow customer", "phone": "9000000099", "customer_kind": "HOUSEHOLD",
	})
	if saleStatus != http.StatusCreated {
		t.Fatalf("create customer status = %d body = %s", saleStatus, saleBody)
	}
	var cust struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(saleBody), &cust); err != nil {
		t.Fatal(err)
	}
	msStatus, _ := postJSONBody(t, server.URL+"/api/v1/milk-sales", operatorToken, map[string]any{
		"customer_id": cust.Data.ID, "quantity_litres": "5", "rate_per_litre_inr": "60", "payment_method": "CASH",
	})
	if msStatus != http.StatusCreated {
		t.Fatalf("operator milk sale status = %d", msStatus)
	}
	adminSalesList, adminSalesBody := getJSONBody(t, server.URL+"/api/v1/milk-sales?page_size=10", adminToken)
	if adminSalesList != http.StatusOK {
		t.Fatalf("admin milk sales list status = %d", adminSalesList)
	}
	if !containsSubstring(adminSalesBody, cust.Data.ID) {
		t.Fatalf("admin milk sales list should include operator sale")
	}
}

func overviewMilkToday(t *testing.T, base, token string) (litres float64, entries int) {
	t.Helper()
	status, body := getJSONBody(t, base+"/api/v1/reports/overview", token)
	if status != http.StatusOK {
		t.Fatalf("overview status = %d body = %s", status, body)
	}
	var payload struct {
		Data struct {
			MilkTodayLitres  string `json:"milk_today_litres"`
			MilkTodayEntries int    `json:"milk_today_entries"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatal(err)
	}
	litres, err := strconv.ParseFloat(payload.Data.MilkTodayLitres, 64)
	if err != nil {
		t.Fatalf("parse milk_today_litres %q: %v", payload.Data.MilkTodayLitres, err)
	}
	return litres, payload.Data.MilkTodayEntries
}

func containsSubstring(haystack, needle string) bool {
	return strings.Contains(haystack, needle)
}