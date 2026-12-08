package bigdatacloud

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"sync"
)

// decodeResponse unmarshals a top-level response once and keeps the original
// JSON on Raw. Nested objects use encoding/json directly, so unknown nested
// keys stay inside that original JSON rather than a second copy.
func decodeResponse(data []byte, dest any) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return errString("response body is empty or null")
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return err
	}
	attachRaw(dest, data)
	return nil
}

func attachRaw(dest any, data []byte) {
	v := reflect.ValueOf(dest)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return
	}
	f := v.FieldByName("Raw")
	if !f.IsValid() || !f.CanSet() || f.Type() != reflect.TypeOf(json.RawMessage(nil)) {
		return
	}
	f.Set(reflect.ValueOf(append(json.RawMessage(nil), data...)))
}

var keyCache sync.Map

// unknownFields returns top-level keys in raw that do not match a JSON name
// of sample. Matching is case-insensitive, as encoding/json is.
func unknownFields(raw json.RawMessage, sample any) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	if len(bytes.TrimSpace(raw)) == 0 {
		return out
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
		return out
	}
	known := cachedKeys(reflect.TypeOf(sample))
	for k, v := range obj {
		if _, ok := known[strings.ToLower(k)]; ok {
			continue
		}
		out[k] = append(json.RawMessage(nil), v...)
	}
	return out
}

func cachedKeys(t reflect.Type) map[string]struct{} {
	for t != nil && t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t == nil {
		return map[string]struct{}{}
	}
	if v, ok := keyCache.Load(t); ok {
		return v.(map[string]struct{})
	}
	out := map[string]struct{}{}
	collectKeys(t, out)
	keyCache.Store(t, out)
	return out
}

func collectKeys(t reflect.Type, out map[string]struct{}) {
	if t == nil {
		return
	}
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		name := strings.Split(tag, ",")[0]
		if f.Anonymous && (name == "" || tag == "") {
			collectKeys(f.Type, out)
			continue
		}
		if name == "" || name == "-" {
			continue
		}
		out[strings.ToLower(name)] = struct{}{}
	}
}
