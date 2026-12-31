package main

type diffRequest struct {
	OldBase64 string `json:"oldBase64"`
	NewBase64 string `json:"newBase64"`
}

type inspectRequest struct {
	Base64 string `json:"base64"`
}
