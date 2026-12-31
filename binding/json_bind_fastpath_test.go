package binding

import (
	stdjson "encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type bindFastObj struct {
	Name string `json:"name" binding:"required"`
	Age  int    `json:"age"  binding:"gte=0"`
}

func bindReq(body string, contentLength int64) *http.Request {
	req, _ := http.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.ContentLength = contentLength
	return req
}

// The fast path (known ContentLength) must match the decoder path
// (ContentLength -1) on result and error.
func TestJSONBindFastPathEquivalence(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"valid", `{"name":"alice","age":33}`},
		{"html chars", `{"name":"<a>&\"b\"","age":1}`},
		{"unicode", `{"name":"héllo 🌏","age":1}`},
		{"trailing data", `{"name":"alice","age":33} {"name":"bob"}`},
		{"trailing garbage", `{"name":"alice","age":33} garbage`},
		{"trailing whitespace", "{\"name\":\"alice\",\"age\":33}  \n"},
		{"empty", ``},
		{"whitespace only", "  \n"},
		{"invalid", `{"name":}`},
		{"truncated", `{"name":"alice","age":`},
		{"validation error", `{"name":"","age":-1}`},
		{"unknown field", `{"name":"alice","age":33,"extra":1}`},
		{"null", `null`},
		{"array into struct", `[1,2]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var fast, slow bindFastObj
			errFast := jsonBinding{}.Bind(bindReq(tc.body, int64(len(tc.body))), &fast)
			errSlow := jsonBinding{}.Bind(bindReq(tc.body, -1), &slow)
			assert.Equal(t, slow, fast)
			if errSlow == nil {
				assert.NoError(t, errFast)
			} else {
				require.Error(t, errFast)
				assert.Equal(t, errSlow.Error(), errFast.Error())
			}
		})
	}
}

func TestJSONBindFastPathContentLengthMismatch(t *testing.T) {
	body := `{"name":"alice","age":33}`
	// Body longer than ContentLength: still fully read.
	var obj bindFastObj
	require.NoError(t, jsonBinding{}.Bind(bindReq(body, 5), &obj))
	assert.Equal(t, "alice", obj.Name)
	// Body shorter than ContentLength: JSON error, not a hang or panic.
	var obj2 bindFastObj
	err := jsonBinding{}.Bind(bindReq(body, int64(len(body))+100), &obj2)
	require.NoError(t, err) // complete JSON value was present
	var obj3 bindFastObj
	err = jsonBinding{}.Bind(bindReq(`{"name":"alice"`, 1000), &obj3)
	require.Error(t, err)
}

func TestJSONBindFastPathLargeBodyUsesDecoder(t *testing.T) {
	body := `{"name":"` + strings.Repeat("a", (1<<20)+10) + `","age":1}`
	var obj bindFastObj
	require.NoError(t, jsonBinding{}.Bind(bindReq(body, int64(len(body))), &obj))
	assert.Len(t, obj.Name, (1<<20)+10)
}

func TestJSONBindDecoderOptionsStillApply(t *testing.T) {
	defer func() { EnableDecoderDisallowUnknownFields = false; EnableDecoderUseNumber = false }()
	EnableDecoderDisallowUnknownFields = true
	var obj bindFastObj
	body := `{"name":"alice","age":33,"extra":1}`
	err := jsonBinding{}.Bind(bindReq(body, int64(len(body))), &obj)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown field")

	EnableDecoderDisallowUnknownFields = false
	EnableDecoderUseNumber = true
	var m map[string]any
	require.NoError(t, jsonBinding{}.Bind(bindReq(`{"n":42}`, 8), &m))
	_, isNumber := m["n"].(stdjson.Number)
	assert.True(t, isNumber, "UseNumber must produce json.Number, got %T", m["n"])
}
