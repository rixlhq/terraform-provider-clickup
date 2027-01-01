package provider

import (
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strconv"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// valueAsStrings extracts a string slice from a Terraform collection value.
func valueAsStrings(v tftypes.Value) ([]string, error) {
	switch v.Type().(type) {
	case tftypes.List, tftypes.Set, tftypes.Tuple:
		var elems []tftypes.Value
		if err := v.As(&elems); err != nil {
			return nil, err
		}
		out := make([]string, 0, len(elems))
		for _, e := range elems {
			if e.IsNull() || !e.IsKnown() {
				continue
			}
			s, err := valueAsString(e)
			if err != nil {
				return nil, err
			}
			out = append(out, s)
		}
		return out, nil
	}
	return nil, fmt.Errorf("cannot use %s as a collection of parameter values", v.Type())
}

// appendQueryValue encodes a Terraform value as a query parameter. Collection
// values are added once per element. When bracketed is true the query key uses
// the "name[]" style that ClickUp uses for array query parameters.
func appendQueryValue(query url.Values, key string, v tftypes.Value, bracketed bool) error {
	if v.IsNull() || !v.IsKnown() {
		return nil
	}
	t := v.Type()
	if t.Is(tftypes.String) || t.Is(tftypes.Number) || t.Is(tftypes.Bool) {
		s, err := valueAsString(v)
		if err != nil {
			return err
		}
		query.Set(key, s)
		return nil
	}
	switch t.(type) {
	case tftypes.List, tftypes.Set, tftypes.Tuple:
		vals, err := valueAsStrings(v)
		if err != nil {
			return err
		}
		k := key
		if bracketed {
			k = key + "[]"
		}
		for _, s := range vals {
			query.Add(k, s)
		}
		return nil
	}
	return fmt.Errorf("cannot use %s as a query parameter value", t)
}

// valueAsString extracts a string representation from a scalar Terraform value.
func valueAsString(v tftypes.Value) (string, error) {
	if v.IsNull() || !v.IsKnown() {
		return "", errors.New("value is null or unknown")
	}
	t := v.Type()
	if t.Is(tftypes.String) {
		var s string
		if err := v.As(&s); err != nil {
			return "", err
		}
		return s, nil
	}
	if t.Is(tftypes.Number) {
		var n big.Float
		if err := v.As(&n); err != nil {
			return "", err
		}
		return n.Text('f', -1), nil
	}
	if t.Is(tftypes.Bool) {
		var b bool
		if err := v.As(&b); err != nil {
			return "", err
		}
		return strconv.FormatBool(b), nil
	}
	return "", fmt.Errorf("cannot use %s as parameter value", t)
}
