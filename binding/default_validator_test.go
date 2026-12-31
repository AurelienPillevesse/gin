// Copyright 2020 Gin Core Team. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package binding

import (
	"errors"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
)

func TestSliceValidationError(t *testing.T) {
	tests := []struct {
		name string
		err  SliceValidationError
		want string
	}{
		{
			"has nil elements",
			SliceValidationError{errors.New("test error"), nil},
			"[0]: test error",
		},
		{"has zero elements", SliceValidationError{}, ""},
		{
			"has one element",
			SliceValidationError{errors.New("test one error")},
			"[0]: test one error",
		},
		{
			"has two elements",
			SliceValidationError{
				errors.New("first error"),
				errors.New("second error"),
			},
			"[0]: first error\n[1]: second error",
		},
		{
			"has many elements",
			SliceValidationError{
				errors.New("first error"),
				errors.New("second error"),
				nil,
				nil,
				nil,
				errors.New("last error"),
			},
			"[0]: first error\n[1]: second error\n[5]: last error",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("SliceValidationError.Error() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDefaultValidator(t *testing.T) {
	type exampleStruct struct {
		A string `binding:"max=8"`
		B int    `binding:"gt=0"`
	}
	tests := []struct {
		name    string
		v       *defaultValidator
		obj     any
		wantErr bool
	}{
		{"validate nil obj", &defaultValidator{}, nil, false},
		{"validate int obj", &defaultValidator{}, 3, false},
		{
			"validate struct failed-1",
			&defaultValidator{},
			exampleStruct{A: "123456789", B: 1},
			true,
		},
		{"validate struct failed-2", &defaultValidator{}, exampleStruct{A: "12345678", B: 0}, true},
		{"validate struct passed", &defaultValidator{}, exampleStruct{A: "12345678", B: 1}, false},
		{
			"validate *struct failed-1",
			&defaultValidator{},
			&exampleStruct{A: "123456789", B: 1},
			true,
		},
		{
			"validate *struct failed-2",
			&defaultValidator{},
			&exampleStruct{A: "12345678", B: 0},
			true,
		},
		{
			"validate *struct passed",
			&defaultValidator{},
			&exampleStruct{A: "12345678", B: 1},
			false,
		},
		{
			"validate []struct failed-1",
			&defaultValidator{},
			[]exampleStruct{{A: "123456789", B: 1}},
			true,
		},
		{
			"validate []struct failed-2",
			&defaultValidator{},
			[]exampleStruct{{A: "12345678", B: 0}},
			true,
		},
		{
			"validate []struct passed",
			&defaultValidator{},
			[]exampleStruct{{A: "12345678", B: 1}},
			false,
		},
		{
			"validate []*struct failed-1",
			&defaultValidator{},
			[]*exampleStruct{{A: "123456789", B: 1}},
			true,
		},
		{
			"validate []*struct failed-2",
			&defaultValidator{},
			[]*exampleStruct{{A: "12345678", B: 0}},
			true,
		},
		{
			"validate []*struct passed",
			&defaultValidator{},
			[]*exampleStruct{{A: "12345678", B: 1}},
			false,
		},
		{
			"validate *[]struct failed-1",
			&defaultValidator{},
			&[]exampleStruct{{A: "123456789", B: 1}},
			true,
		},
		{
			"validate *[]struct failed-2",
			&defaultValidator{},
			&[]exampleStruct{{A: "12345678", B: 0}},
			true,
		},
		{
			"validate *[]struct passed",
			&defaultValidator{},
			&[]exampleStruct{{A: "12345678", B: 1}},
			false,
		},
		{
			"validate *[]*struct failed-1",
			&defaultValidator{},
			&[]*exampleStruct{{A: "123456789", B: 1}},
			true,
		},
		{
			"validate *[]*struct failed-2",
			&defaultValidator{},
			&[]*exampleStruct{{A: "12345678", B: 0}},
			true,
		},
		{
			"validate *[]*struct passed",
			&defaultValidator{},
			&[]*exampleStruct{{A: "12345678", B: 1}},
			false,
		},
		{"validate nil *struct", &defaultValidator{}, (*exampleStruct)(nil), false},
		{"validate **struct to nil", &defaultValidator{}, new(*exampleStruct), false},
		{"validate []*struct with nil element", &defaultValidator{}, []*exampleStruct{nil}, false},
		{
			"validate *[]*struct with nil element failed",
			&defaultValidator{},
			&[]*exampleStruct{nil, {A: "12345678", B: 0}},
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.v.ValidateStruct(tt.obj); (err != nil) != tt.wantErr {
				t.Errorf("defaultValidator.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

type noBindingTags struct {
	Name string `json:"name" form:"name"`
	Age  int    `json:"age" form:"age"`
	At   time.Time
}

type nestedBindingTags struct {
	Name string `binding:"required"`
}

// TestDefaultValidatorSkipNoBindingTags covers the fast path that skips
// validation for struct types with no reachable binding tag, and the
// shapes that must still be validated.
func TestDefaultValidatorSkipNoBindingTags(t *testing.T) {
	type outer struct{ Inner nestedBindingTags }
	type outerPtr struct{ Inner *nestedBindingTags }
	type outerSlice struct{ Items []nestedBindingTags }
	type outerSliceDive struct {
		Items []nestedBindingTags `binding:"dive"`
	}
	type outerMap struct{ Items map[string]nestedBindingTags }
	type outerIface struct{ Item any }
	type outerDash struct {
		Inner nestedBindingTags `binding:"-"`
	}
	type outerUnexported struct{ inner nestedBindingTags }
	type embed struct{ nestedBindingTags }
	type recursive struct {
		Next *recursive
		Name string
	}

	tests := []struct {
		name    string
		obj     any
		wantErr bool
	}{
		{"no tags", &noBindingTags{}, false},
		{"no tags value", noBindingTags{}, false},
		{"nested tags", &outer{}, true},
		{"nested ptr tags", &outerPtr{Inner: &nestedBindingTags{}}, true},
		{"nested nil ptr", &outerPtr{}, false},
		{"slice without dive", &outerSlice{Items: []nestedBindingTags{{}}}, false},
		{"slice with dive", &outerSliceDive{Items: []nestedBindingTags{{}}}, true},
		{"map without dive", &outerMap{Items: map[string]nestedBindingTags{"a": {}}}, false},
		{"interface holding tagged struct", &outerIface{Item: nestedBindingTags{}}, true},
		{"dash tag skips nested", &outerDash{}, false},
		{"unexported field ignored", &outerUnexported{}, false},
		{"embedded tagged struct", &embed{}, true},
		{"recursive no tags", &recursive{Next: &recursive{}}, false},
		{"slice of no tags", []noBindingTags{{}}, false},
		{"slice of tagged", []nestedBindingTags{{}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &defaultValidator{}
			err := v.ValidateStruct(tt.obj)
			if tt.wantErr && err == nil {
				t.Fatal("expected validation error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no validation error, got %v", err)
			}
			// Second call exercises the cached type analysis.
			err = v.ValidateStruct(tt.obj)
			if tt.wantErr && err == nil {
				t.Fatal("expected validation error on cached call")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no validation error on cached call, got %v", err)
			}
		})
	}

	// The no-tag fast path must not even initialize the validator.
	v := &defaultValidator{}
	if err := v.ValidateStruct(&noBindingTags{}); err != nil {
		t.Fatal(err)
	}
	if v.validate != nil {
		t.Fatal("validator was initialized for a type without binding tags")
	}
}

// TestDefaultValidatorEngineDisablesSkip checks that once Engine has been
// accessed, a struct-level validation registered through it applies even
// to a type without binding tags.
func TestDefaultValidatorEngineDisablesSkip(t *testing.T) {
	v := &defaultValidator{}
	if err := v.ValidateStruct(&noBindingTags{}); err != nil {
		t.Fatal(err)
	}
	engine, ok := v.Engine().(*validator.Validate)
	if !ok {
		t.Fatalf("unexpected engine type %T", v.Engine())
	}
	engine.RegisterStructValidation(func(sl validator.StructLevel) {
		sl.ReportError(sl.Current().Interface(), "Name", "Name", "customstruct", "")
	}, noBindingTags{})
	if err := v.ValidateStruct(&noBindingTags{}); err == nil {
		t.Fatal("expected struct-level validation error after Engine access")
	}
}
