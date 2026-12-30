package validation

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

type sample struct {
	Username string `json:"username" validate:"required,min=3"`
}

func TestDecodeJSON_RejectsUnknownFields(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"username":"admin","extra":true}`))
	rec := httptest.NewRecorder()
	var dst sample
	if err := DecodeJSON(rec, req, &dst, 1024); err == nil {
		t.Fatal("expected unknown field error")
	}
}

func TestStruct_Required(t *testing.T) {
	if err := Struct(sample{}); err == nil {
		t.Fatal("expected validation error")
	}
}
