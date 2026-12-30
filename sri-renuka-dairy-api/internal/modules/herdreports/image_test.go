package herdreports

import "testing"

func TestDetectImage(t *testing.T) {
	jpeg := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46}
	contentType, ext, err := DetectImage(jpeg)
	if err != nil || contentType != "image/jpeg" || ext != ".jpg" {
		t.Fatalf("jpeg detect = %s %s %v", contentType, ext, err)
	}
	png := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00}
	contentType, ext, err = DetectImage(png)
	if err != nil || contentType != "image/png" || ext != ".png" {
		t.Fatalf("png detect = %s %s %v", contentType, ext, err)
	}
	if _, _, err := DetectImage([]byte("not-an-image")); err == nil {
		t.Fatal("expected invalid image to fail")
	}
}
