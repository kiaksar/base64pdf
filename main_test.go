package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var samplePDF = []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\n%%EOF\n")

func TestRoundTripEncodeDecode(t *testing.T) {
	b64, err := encodePDFToBase64(samplePDF, false)
	if err != nil {
		t.Fatalf("encodePDFToBase64 failed: %v", err)
	}

	decoded, err := decodeBase64PDF(b64)
	if err != nil {
		t.Fatalf("decodeBase64PDF failed: %v", err)
	}

	if !bytes.Equal(decoded, samplePDF) {
		t.Fatalf("round-trip mismatch: got %q, want %q", decoded, samplePDF)
	}
}

func TestDecodeHandlesDataURIAndWhitespace(t *testing.T) {
	b64, err := encodePDFToBase64(samplePDF, true)
	if err != nil {
		t.Fatalf("encodePDFToBase64 failed: %v", err)
	}
	// Inject newlines and spaces
	withWhitespace := "  " + b64[:35] + "\n\r\t " + b64[35:] + "  "

	decoded, err := decodeBase64PDF(withWhitespace)
	if err != nil {
		t.Fatalf("decodeBase64PDF failed: %v", err)
	}
	if !bytes.Equal(decoded, samplePDF) {
		t.Fatalf("decoded mismatch")
	}
}

func TestDecodeRejectsInvalidInputs(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"empty", "   "},
		{"not base64", "%%%not-valid-base64%%%"},
		{"valid base64 not pdf", "SGVsbG8gd29ybGQ="}, // "Hello world"
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := decodeBase64PDF(tc.input); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestHTTPEndpoints(t *testing.T) {
	router := newRouter(nil)

	// 1. GET /
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Base64") {
		t.Fatalf("GET / failed: code=%d", rec.Code)
	}

	// 2. POST /api/encode (multipart)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", "test.pdf")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write(samplePDF)
	_ = mw.Close()

	req = httptest.NewRequest(http.MethodPost, "/api/encode", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/encode failed: code=%d body=%s", rec.Code, rec.Body.String())
	}

	var encResp struct {
		Base64 string `json:"base64"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &encResp); err != nil {
		t.Fatalf("invalid JSON from /api/encode: %v", err)
	}

	// 3. POST /api/decode
	payload, _ := json.Marshal(map[string]string{
		"base64":   encResp.Base64,
		"filename": "out",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/decode", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/decode failed: code=%d body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Fatalf("unexpected Content-Type: %s", ct)
	}
	if !bytes.Equal(rec.Body.Bytes(), samplePDF) {
		t.Fatalf("decoded PDF bytes mismatch")
	}
}
