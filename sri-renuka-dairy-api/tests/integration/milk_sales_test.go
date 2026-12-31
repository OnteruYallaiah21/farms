package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"sri-renuka-dairy-api/tests/harness"
)

func TestAPI_MilkSalesOperatorFlow(t *testing.T) {
	server := harness.StartAPI(t)
	operatorToken := login(t, server.URL, "operator", "Operator123!")

	customerStatus, customerBody := postJSONBody(t, server.URL+"/api/v1/milk-customers", operatorToken, map[string]any{
		"name":          "Ravi household",
		"phone":         "9876543210",
		"customer_kind": "HOUSEHOLD",
	})
	if customerStatus != http.StatusCreated {
		t.Fatalf("create customer status = %d body = %s", customerStatus, customerBody)
	}
	var customer struct {
		Data struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(customerBody), &customer); err != nil {
		t.Fatal(err)
	}

	saleStatus, saleBody := postJSONBody(t, server.URL+"/api/v1/milk-sales", operatorToken, map[string]any{
		"customer_id":        customer.Data.ID,
		"quantity_litres":    "12",
		"rate_per_litre_inr": "65",
		"payment_method":     "CASH",
		"notes":              "morning delivery",
	})
	if saleStatus != http.StatusCreated {
		t.Fatalf("create sale status = %d body = %s", saleStatus, saleBody)
	}
	var sale struct {
		Data struct {
			ID             string `json:"id"`
			TotalINR       string `json:"total_inr"`
			CustomerName   string `json:"customer_name"`
			QuantityLitres string `json:"quantity_litres"`
			Version        int    `json:"version"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(saleBody), &sale); err != nil {
		t.Fatal(err)
	}
	if sale.Data.TotalINR != "780.00" || sale.Data.CustomerName != "Ravi household" || sale.Data.QuantityLitres != "12.000" {
		t.Fatalf("unexpected sale: %s", saleBody)
	}

	patchStatus, patchBody := patchJSONBody(t, server.URL+"/api/v1/milk-sales/"+sale.Data.ID, operatorToken, map[string]any{
		"quantity_litres":    "10",
		"rate_per_litre_inr": "65",
		"payment_method":     "UPI",
		"version":            sale.Data.Version,
	})
	if patchStatus != http.StatusOK {
		t.Fatalf("patch sale status = %d body = %s", patchStatus, patchBody)
	}

	listStatus, listBody := getJSONBody(t, server.URL+"/api/v1/milk-sales?page=1&page_size=10", operatorToken)
	if listStatus != http.StatusOK {
		t.Fatalf("list sales status = %d body = %s", listStatus, listBody)
	}
}

func patchJSONBody(t *testing.T, url, token string, body any) (int, string) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPatch, url, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(payload)
}

func getJSONBody(t *testing.T, url, token string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(payload)
}
