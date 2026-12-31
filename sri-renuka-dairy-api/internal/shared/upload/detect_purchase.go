package upload

import (
	"bytes"
	"path/filepath"
	"strings"
	"unicode/utf8"

	apperrors "sri-renuka-dairy-api/internal/shared/errors"
)

// DetectPurchaseBill validates purchase bill uploads: images, PDF, plain text, or Word (DOCX).
func DetectPurchaseBill(data []byte, filename string) (contentType, extension string, err error) {
	if len(data) == 0 {
		return "", "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
			Field:   "file",
			Message: "Attach a bill file (PNG, JPG, PDF, TXT, or DOCX)",
		}})
	}
	if ct, ext, tryErr := DetectBillReceipt(data); tryErr == nil {
		return ct, ext, nil
	}
	if bytes.HasPrefix(data, []byte{0x50, 0x4B, 0x03, 0x04}) {
		ext := strings.ToLower(filepath.Ext(filename))
		if ext == ".docx" || bytes.Contains(data[:min(len(data), 8192)], []byte("word/")) {
			return "application/vnd.openxmlformats-officedocument.wordprocessingml.document", ".docx", nil
		}
	}
	ext := strings.ToLower(filepath.Ext(filename))
	if ext == ".txt" && isLikelyText(data) {
		return "text/plain", ".txt", nil
	}
	return "", "", apperrors.Validation("Request validation failed", []apperrors.FieldError{{
		Field:   "file",
		Message: "Attach PNG, JPG, PDF, TXT, or DOCX",
	}})
}

func isLikelyText(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	sample := data
	if len(sample) > 4096 {
		sample = sample[:4096]
	}
	if !utf8.Valid(sample) {
		return false
	}
	for _, b := range sample {
		if b == 0 {
			return false
		}
	}
	return true
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
