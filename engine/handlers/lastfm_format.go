package handlers

import (
	"encoding/json"
	"encoding/xml"
	"net/http"
	"strings"
)

const (
	lfmErrInvalidMethod    = 3
	lfmErrAuthFailed       = 4
	lfmErrInvalidParams    = 6
	lfmErrOperationFailed  = 8
	lfmErrInvalidSession   = 9
	lfmErrInvalidAPIKey    = 10
	lfmErrUnauthorizedTok  = 14
	lfmErrExpiredToken     = 15
)

type lfmErrorEnvelope struct {
	Error   int    `json:"error" xml:"-"`
	Message string `json:"message" xml:"-"`
}

type lfmXMLWrapper struct {
	XMLName xml.Name `xml:"lfm"`
	Status  string   `xml:"status,attr"`
	Inner   any      `xml:",any"`
}

type lfmXMLError struct {
	XMLName xml.Name `xml:"error"`
	Code    int      `xml:"code,attr"`
	Message string   `xml:",chardata"`
}

func isJSONFormat(r *http.Request) bool {
	if strings.EqualFold(r.URL.Query().Get("format"), "json") {
		return true
	}
	return strings.EqualFold(r.FormValue("format"), "json")
}

func writeLfmError(w http.ResponseWriter, r *http.Request, code int, msg string) {
	status := http.StatusBadRequest
	switch code {
	case lfmErrAuthFailed, lfmErrInvalidSession, lfmErrInvalidAPIKey, lfmErrUnauthorizedTok:
		status = http.StatusForbidden
	case lfmErrOperationFailed:
		status = http.StatusInternalServerError
	}
	if isJSONFormat(r) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(lfmErrorEnvelope{Error: code, Message: msg})
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(lfmXMLWrapper{
		Status: "failed",
		Inner:  lfmXMLError{Code: code, Message: msg},
	})
}

func writeLfmSuccess(w http.ResponseWriter, r *http.Request, jsonPayload any, xmlInner any) {
	if isJSONFormat(r) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(jsonPayload)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(lfmXMLWrapper{
		Status: "ok",
		Inner:  xmlInner,
	})
}
