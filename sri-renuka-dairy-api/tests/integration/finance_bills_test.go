package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"sync"
	"testing"

	"sri-renuka-dairy-api/tests/harness"
)

func TestAPI_AdminFinanceBillsAndApprovals(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")
	operatorToken := login(t, server.URL, "operator", "Operator123!")

	status, body := postJSONBody(t, server.URL+"/api/v1/financial-entries", adminToken, map[string]any{
		"entry_date":  "2026-12-24",
		"category":    "FEED",
		"description": "Concentrate purchase",
		"amount_inr":  "2500.00",
		"method":      "CASH",
		"payee":       "Local mill",
	})
	if status != http.StatusCreated {
		t.Fatalf("financial entry status = %d body = %s", status, body)
	}
	var financeCreated struct {
		Data struct {
			CreatedBy struct {
				Username string `json:"username"`
			} `json:"created_by"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &financeCreated); err != nil {
		t.Fatal(err)
	}
	if financeCreated.Data.CreatedBy.Username != "admin" {
		t.Fatalf("expected financial created_by metadata: %s", body)
	}
	assertStatus(t, server.URL+"/api/v1/financial-entries", operatorToken, http.StatusForbidden)

	adminCreateStatus, adminCreateBody := postJSONBody(t, server.URL+"/api/v1/bills", adminToken, map[string]any{
		"vendor_name": "Admin Vendor",
		"bill_date":   "2026-12-24",
		"category":    "FEED",
		"description": "Admin cannot submit operator expenses",
		"total_inr":   "100.00",
		"receipt_ref": "RCPT-ADMIN",
		"submit":      true,
	})
	if adminCreateStatus != http.StatusForbidden {
		t.Fatalf("admin bill create status = %d body = %s", adminCreateStatus, adminCreateBody)
	}

	status, body = postJSONBody(t, server.URL+"/api/v1/bills", operatorToken, map[string]any{
		"vendor_name":  "Green Feeds",
		"vendor_phone": "9876543210",
		"bill_date":    "2026-12-24",
		"invoice_no":   "GF-11",
		"category":     "FEED",
		"description":  "Cattle feed bags",
		"total_inr":    "4800.00",
		"paid_inr":     "0",
		"method":       "UPI",
		"receipt_ref":  "RCPT-11",
		"submit":       true,
	})
	if status != http.StatusCreated {
		t.Fatalf("bill status = %d body = %s", status, body)
	}
	var created struct {
		Data struct {
			ID          string  `json:"id"`
			Version     int     `json:"version"`
			VendorPhone *string `json:"vendor_phone"`
			SubmittedBy struct {
				Username string `json:"username"`
			} `json:"submitted_by"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}
	if created.Data.SubmittedBy.Username != "operator" {
		t.Fatalf("expected bill submitter metadata: %s", body)
	}
	if created.Data.VendorPhone == nil || *created.Data.VendorPhone != "9876543210" {
		t.Fatalf("vendor_phone = %v body = %s", created.Data.VendorPhone, body)
	}

	assertStatus(t, server.URL+"/api/v1/bills?status=SUBMITTED", adminToken, http.StatusOK)
	decideStatus, decideBody := postJSONBody(t, server.URL+"/api/v1/bills/"+created.Data.ID+"/decisions", operatorToken, map[string]any{
		"decision":         "approve",
		"comment":          "Operator cannot approve",
		"expected_version": created.Data.Version,
	})
	if decideStatus != http.StatusForbidden {
		t.Fatalf("operator decision status = %d body = %s", decideStatus, decideBody)
	}
	decideStatus, decideBody = postJSONBody(t, server.URL+"/api/v1/bills/"+created.Data.ID+"/decisions", adminToken, map[string]any{
		"decision":         "approve",
		"comment":          "Receipt matches the feed delivery.",
		"expected_version": created.Data.Version,
	})
	if decideStatus != http.StatusOK {
		t.Fatalf("admin decision status = %d body = %s", decideStatus, decideBody)
	}
	var decided struct {
		Data struct {
			Decision struct {
				DecidedBy struct {
					Username string `json:"username"`
				} `json:"decided_by"`
			} `json:"decision"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(decideBody), &decided); err != nil {
		t.Fatal(err)
	}
	if decided.Data.Decision.DecidedBy.Username != "admin" {
		t.Fatalf("expected bill decision metadata: %s", decideBody)
	}
}

func TestAPI_AnyAdminCanApproveOperatorBill(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")
	operatorToken := login(t, server.URL, "operator", "Operator123!")

	createAdminStatus, createAdminBody := postJSONBody(t, server.URL+"/api/v1/users", adminToken, map[string]string{
		"username": "nightadmin", "password": "Admin123!", "display_name": "Night Admin", "role": "ADMIN",
		"email": "nightadmin@sri-renuka.local", "phone": "9000000002",
	})
	if createAdminStatus != http.StatusCreated {
		t.Fatalf("create second admin status = %d body = %s", createAdminStatus, createAdminBody)
	}
	secondAdminToken := login(t, server.URL, "nightadmin", "Admin123!")
	changeStatus, changeBody := postJSONBody(t, server.URL+"/api/v1/auth/change-password", secondAdminToken, map[string]string{
		"current_password": "Admin123!",
		"new_password":     "NightAdmin123!",
	})
	if changeStatus != http.StatusOK {
		t.Fatalf("second admin change-password status = %d body = %s", changeStatus, changeBody)
	}
	secondAdminToken = login(t, server.URL, "nightadmin", "NightAdmin123!")

	status, body := postJSONBody(t, server.URL+"/api/v1/bills", operatorToken, map[string]any{
		"vendor_name": "Village Medical",
		"bill_date":   "2026-12-24",
		"invoice_no":  "VM-21",
		"category":    "MEDICAL",
		"description": "Buffalo medicine",
		"total_inr":   "900.00",
		"paid_inr":    "900.00",
		"method":      "CASH",
		"receipt_ref": "RCPT-21",
		"submit":      true,
	})
	if status != http.StatusCreated {
		t.Fatalf("bill status = %d body = %s", status, body)
	}
	var created struct {
		Data struct {
			ID      string `json:"id"`
			Version int    `json:"version"`
			Status  string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}
	if created.Data.Status != "SUBMITTED" {
		t.Fatalf("bill status = %s, want SUBMITTED", created.Data.Status)
	}

	assertStatus(t, server.URL+"/api/v1/bills?status=SUBMITTED", secondAdminToken, http.StatusOK)
	decideStatus, decideBody := postJSONBody(t, server.URL+"/api/v1/bills/"+created.Data.ID+"/decisions", secondAdminToken, map[string]any{
		"decision":         "approve",
		"comment":          "Second admin approved the medical bill.",
		"expected_version": created.Data.Version,
	})
	if decideStatus != http.StatusOK {
		t.Fatalf("second admin decision status = %d body = %s", decideStatus, decideBody)
	}
}

func TestAPI_OperatorBillReceiptPhoto(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")
	operatorToken := login(t, server.URL, "operator", "Operator123!")

	status, body := postJSONBody(t, server.URL+"/api/v1/bills", operatorToken, map[string]any{
		"vendor_name": "Feed Depot",
		"bill_date":   "2026-12-24",
		"category":    "FEED",
		"description": "Hay purchase with photo",
		"total_inr":   "1200.00",
		"submit":      false,
	})
	if status != http.StatusCreated {
		t.Fatalf("draft bill status = %d body = %s", status, body)
	}
	var created struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}
	uploadStatus, uploadBody := postBillAttachment(t, server.URL, operatorToken, created.Data.ID)
	if uploadStatus != http.StatusCreated {
		t.Fatalf("upload status = %d body = %s", uploadStatus, uploadBody)
	}
	var uploaded struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(uploadBody), &uploaded); err != nil {
		t.Fatal(err)
	}
	submitStatus, submitBody := postJSONBody(t, server.URL+"/api/v1/bills/"+created.Data.ID+"/submit", operatorToken, map[string]any{})
	if submitStatus != http.StatusOK {
		t.Fatalf("submit status = %d body = %s", submitStatus, submitBody)
	}
	downloadStatus, _ := getAuthorizedBinary(t, server.URL+"/api/v1/bills/"+created.Data.ID+"/attachments/"+uploaded.Data.ID, adminToken)
	if downloadStatus != http.StatusOK {
		t.Fatalf("admin download status = %d", downloadStatus)
	}
}

func postBillAttachment(t *testing.T, base, token, billID string) (int, string) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", "receipt.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(tinyBillPNG()); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, base+"/api/v1/bills/"+billID+"/attachments", &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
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

func getAuthorizedBinary(t *testing.T, url, token string) (int, []byte) {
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
	return resp.StatusCode, payload
}

func TestAPI_BillDecision_ConcurrentRequests(t *testing.T) {
	server := harness.StartAPI(t)
	adminToken := login(t, server.URL, "admin", "Admin123!")
	operatorToken := login(t, server.URL, "operator", "Operator123!")

	status, body := postJSONBody(t, server.URL+"/api/v1/bills", operatorToken, map[string]any{
		"vendor_name": "Concurrent Vendor",
		"bill_date":   "2026-12-25",
		"category":    "SUPPLY",
		"description": "Race test bill",
		"total_inr":   "900.00",
		"receipt_ref": "RCPT-RACE",
		"submit":      true,
	})
	if status != http.StatusCreated {
		t.Fatalf("bill status = %d body = %s", status, body)
	}
	var created struct {
		Data struct {
			ID      string `json:"id"`
			Version int    `json:"version"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}

	type result struct {
		status int
		body   string
	}
	results := make(chan result, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		st, payload := postJSONBody(t, server.URL+"/api/v1/bills/"+created.Data.ID+"/decisions", adminToken, map[string]any{
			"decision":         "approve",
			"comment":          "Approve concurrent A",
			"expected_version": created.Data.Version,
		})
		results <- result{st, payload}
	}()
	go func() {
		defer wg.Done()
		st, payload := postJSONBody(t, server.URL+"/api/v1/bills/"+created.Data.ID+"/decisions", adminToken, map[string]any{
			"decision":         "reject",
			"comment":          "Reject concurrent B",
			"expected_version": created.Data.Version,
		})
		results <- result{st, payload}
	}()
	wg.Wait()
	close(results)

	var okCount, conflictCount int
	for r := range results {
		switch r.status {
		case http.StatusOK:
			okCount++
		case http.StatusConflict:
			conflictCount++
		default:
			t.Fatalf("unexpected decision status %d body=%s", r.status, r.body)
		}
	}
	if okCount != 1 || conflictCount != 1 {
		t.Fatalf("expected one success and one conflict, got ok=%d conflict=%d", okCount, conflictCount)
	}
}

func tinyBillPNG() []byte {
	return []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
		0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
		0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
		0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
		0x42, 0x60, 0x82,
	}
}
