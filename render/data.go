// Copyright 2014 Manu Martinez-Almeida. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package render

import (
	"net/http"
	"strconv"
)

// Data contains ContentType and bytes data.
type Data struct {
	ContentType string
	Data        []byte
}

// Shared Content-Type values for the types Data is commonly called with, so
// WriteContentType does not allocate a slice per response. As with the other
// renders' shared values, callers must not mutate the header slice.
var (
	octetStreamContentType = []string{"application/octet-stream"}
	plainBareContentType   = []string{"text/plain"}
)

// Render (Data) writes data with custom ContentType.
func (r Data) Render(w http.ResponseWriter) (err error) {
	r.WriteContentType(w)
	if len(r.Data) > 0 {
		w.Header()["Content-Length"] = []string{strconv.Itoa(len(r.Data))}
	}
	_, err = w.Write(r.Data)
	return err
}

// WriteContentType (Data) writes custom ContentType.
func (r Data) WriteContentType(w http.ResponseWriter) {
	switch r.ContentType {
	case "application/octet-stream":
		writeContentType(w, octetStreamContentType)
	case "text/plain":
		writeContentType(w, plainBareContentType)
	case "text/plain; charset=utf-8":
		writeContentType(w, plainContentType)
	case "application/json":
		writeContentType(w, jsonASCIIContentType)
	case "application/json; charset=utf-8":
		writeContentType(w, jsonContentType)
	case "text/html; charset=utf-8":
		writeContentType(w, htmlContentType)
	default:
		writeContentType(w, []string{r.ContentType})
	}
}
