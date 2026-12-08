package bigdatacloud

import (
	"encoding/json"
	"reflect"
	"strings"
)

// rawAndExtra keeps the original object and any key the typed model does not
// declare. The typed decode already happened. This second decode only indexes
// raw values by key so unknown fields can be kept. Folding both into one pass
// would reimplement encoding/json for embedded structs and BigCount.
func rawAndExtra(data []byte, sample any) (json.RawMessage, map[string]json.RawMessage) {
	raw := append(json.RawMessage(nil), data...)
	extra := map[string]json.RawMessage{}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil || obj == nil {
		return raw, extra
	}
	known := jsonKeys(reflect.TypeOf(sample))
	for k, v := range obj {
		if !known[k] {
			extra[k] = append(json.RawMessage(nil), v...)
		}
	}
	return raw, extra
}

func jsonKeys(t reflect.Type) map[string]bool {
	if t == nil {
		return map[string]bool{}
	}
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	out := map[string]bool{}
	if t.Kind() != reflect.Struct {
		return out
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		name := strings.Split(tag, ",")[0]
		if f.Anonymous && (name == "" || tag == "") {
			for k := range jsonKeys(f.Type) {
				out[k] = true
			}
			continue
		}
		if name == "" || name == "-" {
			continue
		}
		out[name] = true
	}
	return out
}
