// Copyright 2017 Manu Martinez-Almeida. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package binding

import (
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/go-playground/validator/v10"
)

type defaultValidator struct {
	once     sync.Once
	validate *validator.Validate
	// engineAccessed is set when Engine exposes the underlying validator,
	// after which struct-level validations, custom type functions or a
	// different tag name may apply to types without binding tags, so the
	// no-tag fast path in validateStruct is disabled.
	engineAccessed atomic.Bool
	// needsValidation caches, per struct type, whether any binding tag is
	// reachable from it. It grows by one entry per validated struct type
	// and is replaced copy-on-write so reads need no lock.
	needsValidation   atomic.Pointer[map[reflect.Type]bool]
	needsValidationMu sync.Mutex
}

type SliceValidationError []error

// Error concatenates all error elements in SliceValidationError into a single string separated by \n.
func (err SliceValidationError) Error() string {
	if len(err) == 0 {
		return ""
	}

	var b strings.Builder
	for i := range len(err) {
		if err[i] != nil {
			if b.Len() > 0 {
				b.WriteString("\n")
			}
			b.WriteString("[")
			b.WriteString(strconv.Itoa(i))
			b.WriteString("]: ")
			b.WriteString(err[i].Error())
		}
	}
	return b.String()
}

var _ StructValidator = (*defaultValidator)(nil)

// ValidateStruct receives any kind of type, but only performed struct or pointer to struct type.
func (v *defaultValidator) ValidateStruct(obj any) error {
	if obj == nil {
		return nil
	}

	value := reflect.ValueOf(obj)
	switch value.Kind() {
	case reflect.Pointer:
		if value.IsNil() {
			return nil
		}
		if value.Elem().Kind() != reflect.Struct {
			return v.ValidateStruct(value.Elem().Interface())
		}
		return v.validateStruct(obj)
	case reflect.Struct:
		return v.validateStruct(obj)
	case reflect.Slice, reflect.Array:
		count := value.Len()
		validateRet := make(SliceValidationError, 0)
		for i := range count {
			if err := v.ValidateStruct(value.Index(i).Interface()); err != nil {
				validateRet = append(validateRet, err)
			}
		}
		if len(validateRet) == 0 {
			return nil
		}
		return validateRet
	default:
		return nil
	}
}

// validateStruct receives struct type
func (v *defaultValidator) validateStruct(obj any) error {
	// A struct type with no reachable binding tag cannot fail validation,
	// so skip the validator walk entirely. This is the common case for
	// binding targets that only carry form/json tags.
	if !v.engineAccessed.Load() && !v.typeNeedsValidation(reflect.TypeOf(obj)) {
		return nil
	}
	v.lazyinit()
	return v.validate.Struct(obj)
}

func (v *defaultValidator) typeNeedsValidation(t reflect.Type) bool {
	if cache := v.needsValidation.Load(); cache != nil {
		if need, ok := (*cache)[t]; ok {
			return need
		}
	}
	need := structNeedsValidation(t, make(map[reflect.Type]bool))
	v.needsValidationMu.Lock()
	defer v.needsValidationMu.Unlock()
	cache := make(map[reflect.Type]bool)
	if old := v.needsValidation.Load(); old != nil {
		if cached, ok := (*old)[t]; ok {
			return cached
		}
		for key, value := range *old {
			cache[key] = value
		}
	}
	cache[t] = need
	v.needsValidation.Store(&cache)
	return need
}

// structNeedsValidation reports whether validator.Struct could report an
// error for the struct type t: a binding tag other than "-" on a field, or
// on a nested struct, pointer to struct, embedded struct or interface field
// reachable from t. Slice and map fields are only traversed by the
// validator when their own tag asks for it (dive), which the tag check
// already covers, and unexported named fields are ignored by the validator
// even when tagged, so neither is followed. A "-" tag stops the descent
// into that field, matching the validator.
func structNeedsValidation(t reflect.Type, seen map[reflect.Type]bool) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct || seen[t] {
		return false
	}
	seen[t] = true
	for i := range t.NumField() {
		field := t.Field(i)
		if field.PkgPath != "" && !field.Anonymous {
			continue
		}
		if tag, ok := field.Tag.Lookup("binding"); ok {
			if tag == "-" {
				continue
			}
			if tag != "" {
				return true
			}
		}
		fieldType := field.Type
		for fieldType.Kind() == reflect.Pointer {
			fieldType = fieldType.Elem()
		}
		switch fieldType.Kind() {
		case reflect.Struct:
			if structNeedsValidation(fieldType, seen) {
				return true
			}
		case reflect.Interface:
			// The dynamic value may be a struct with binding tags.
			return true
		}
	}
	return false
}

// Engine returns the underlying validator engine which powers the default
// Validator instance. This is useful if you want to register custom validations
// or struct level validations. See validator GoDoc for more info -
// https://pkg.go.dev/github.com/go-playground/validator/v10
func (v *defaultValidator) Engine() any {
	v.engineAccessed.Store(true)
	v.lazyinit()
	return v.validate
}

func (v *defaultValidator) lazyinit() {
	v.once.Do(func() {
		v.validate = validator.New()
		v.validate.SetTagName("binding")
	})
}
