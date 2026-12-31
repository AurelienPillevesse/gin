// Copyright 2014 Manu Martinez-Almeida. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package binding

import (
	"bytes"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin/codec/json"
)

// EnableDecoderUseNumber is used to call the UseNumber method on the JSON
// Decoder instance. UseNumber causes the Decoder to unmarshal a number into an
// any as a Number instead of as a float64.
var EnableDecoderUseNumber = false

// EnableDecoderDisallowUnknownFields is used to call the DisallowUnknownFields method
// on the JSON Decoder instance. DisallowUnknownFields causes the Decoder to
// return an error when the destination is a struct and the input contains object
// keys which do not match any non-ignored, exported fields in the destination.
var EnableDecoderDisallowUnknownFields = false

var errInvalidRequest = errors.New("invalid request")

type jsonBinding struct{}

func (jsonBinding) Name() string {
	return "json"
}

func (jsonBinding) Bind(req *http.Request, obj any) error {
	if req == nil || req.Body == nil {
		return errInvalidRequest
	}
	if !EnableDecoderUseNumber && !EnableDecoderDisallowUnknownFields &&
		req.ContentLength >= 0 && req.ContentLength <= maxJSONBindBody {
		body, err := readRequestBody(req)
		if err != nil {
			return err
		}
		if err := json.API.Unmarshal(body, obj); err == nil {
			return validate(obj)
		}
		// Fall back to the decoder so trailing data is still accepted and
		// errors (including io.EOF for an empty body) match the decoder path.
		return decodeJSON(bytes.NewReader(body), obj)
	}
	return decodeJSON(req.Body, obj)
}

// maxJSONBindBody bounds the bodies read fully into memory by Bind. Larger
// or chunked bodies keep the streaming decoder path.
const maxJSONBindBody = 1 << 20

// readRequestBody reads req.Body into a slice preallocated to ContentLength.
func readRequestBody(req *http.Request) ([]byte, error) {
	// +1 so a body of exactly ContentLength does not grow on the EOF read.
	body := make([]byte, 0, req.ContentLength+1)
	for {
		if len(body) == cap(body) {
			body = append(body, 0)[:len(body)]
		}
		n, err := req.Body.Read(body[len(body):cap(body)])
		body = body[:len(body)+n]
		if err == io.EOF {
			return body, nil
		}
		if err != nil {
			return body, err
		}
	}
}

func (jsonBinding) BindBody(body []byte, obj any) error {
	return decodeJSON(bytes.NewReader(body), obj)
}

func decodeJSON(r io.Reader, obj any) error {
	decoder := json.API.NewDecoder(r)
	if EnableDecoderUseNumber {
		decoder.UseNumber()
	}
	if EnableDecoderDisallowUnknownFields {
		decoder.DisallowUnknownFields()
	}
	if err := decoder.Decode(obj); err != nil {
		return err
	}
	return validate(obj)
}
