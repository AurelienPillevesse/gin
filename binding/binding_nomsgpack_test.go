// Copyright 2020 Gin Core Team. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

//go:build nomsgpack

package binding

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBindingDefaultNoMsgPack(t *testing.T) {
	assert.Equal(t, Form, Default(http.MethodPost, MIMEMSGPACK))
	assert.Equal(t, Form, Default(http.MethodPut, MIMEMSGPACK2))
}
