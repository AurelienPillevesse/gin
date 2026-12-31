// Copyright 2017 Manu Martinez-Almeida. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

//go:build !nomsgpack

package binding

var MsgPack BindingBody = msgpackBinding{}

func msgpackDefault(contentType string) Binding {
	switch contentType {
	case MIMEMSGPACK, MIMEMSGPACK2:
		return MsgPack
	default:
		return nil
	}
}
