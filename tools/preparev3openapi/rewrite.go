package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

const (
	numberType  = `"number"`
	integerType = `"integer", "format": "int64"`
)

// prepare edits the target "type" values in place, leaving every other byte (and
// therefore the property order ogen generates from) untouched.
func prepare(raw []byte) ([]byte, error) {
	spec, err := decode(raw)
	if err != nil {
		return nil, err
	}
	wanted := map[string]bool{}
	for _, pointer := range targetSchemas(spec) {
		wanted[pointer+"/type"] = true
	}

	scanner := &scanner{dec: json.NewDecoder(bytes.NewReader(raw)), wanted: wanted}
	if err := scanner.value(""); err != nil {
		return nil, err
	}
	if len(scanner.ends) != len(wanted) {
		return nil, fmt.Errorf("located %d of %d schemas", len(scanner.ends), len(wanted))
	}

	var out bytes.Buffer
	last := 0
	for _, end := range scanner.ends {
		out.Write(raw[last : end-len(numberType)])
		out.WriteString(integerType)
		last = end
	}
	out.Write(raw[last:])
	return out.Bytes(), nil
}

// scanner records, in document order, where each wanted value ends.
type scanner struct {
	dec    *json.Decoder
	wanted map[string]bool
	ends   []int
}

func (s *scanner) value(pointer string) error {
	token, err := s.dec.Token()
	if err != nil {
		return err
	}
	if s.wanted[pointer] {
		s.ends = append(s.ends, int(s.dec.InputOffset()))
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	for i := 0; s.dec.More(); i++ {
		child := strconv.Itoa(i)
		if delim == '{' {
			key, err := s.dec.Token()
			if err != nil {
				return err
			}
			child = escape(fmt.Sprint(key))
		}
		if err := s.value(pointer + "/" + child); err != nil {
			return err
		}
	}
	_, err = s.dec.Token() // closing delimiter
	return err
}
