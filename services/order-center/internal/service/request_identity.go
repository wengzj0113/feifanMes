package service

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
)

const (
	headerTenantID = "X-Tenant-ID"
	headerUserID   = "X-User-ID"
)

func parseIntHeader(r *http.Request, name string) int64 {
	v := r.Header.Get(name)
	if v == "" {
		return 0
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0
	}
	return n
}

// TenantIDFromRequest prefers gateway-injected X-Tenant-ID, then query ?tenant_id= (legacy).
func TenantIDFromRequest(r *http.Request) int64 {
	if v := parseIntHeader(r, headerTenantID); v > 0 {
		return v
	}
	tid, _ := strconv.ParseInt(r.URL.Query().Get("tenant_id"), 10, 64)
	return tid
}

// UserIDFromRequest returns X-User-ID from api-gateway JWT propagation (0 if absent).
func UserIDFromRequest(r *http.Request) int64 {
	return parseIntHeader(r, headerUserID)
}

// DecodeJSONBodyOrEmpty decodes JSON into dst; empty body yields nil without error.
func DecodeJSONBodyOrEmpty(r *http.Request, dst interface{}) error {
	if r.Body == nil {
		return nil
	}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		if err == io.EOF {
			return nil
		}
		return err
	}
	return nil
}
