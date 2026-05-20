package support

import (
	"encoding/json"
	"fmt"
	"reflect"
)

func AssertExactMatch(actual, expected []byte) error {
	var a, e interface{}
	if err := json.Unmarshal(actual, &a); err != nil {
		return fmt.Errorf("failed to parse actual JSON: %w\nactual: %s", err, string(actual))
	}
	if err := json.Unmarshal(expected, &e); err != nil {
		return fmt.Errorf("failed to parse expected JSON: %w\nexpected: %s", err, string(expected))
	}
	if err := deepEqual(a, e, "$"); err != nil {
		return fmt.Errorf("exact match failed: %w", err)
	}
	return nil
}

func AssertSubsetMatch(actual, expected []byte) error {
	var a, e interface{}
	if err := json.Unmarshal(actual, &a); err != nil {
		return fmt.Errorf("failed to parse actual JSON: %w\nactual: %s", err, string(actual))
	}
	if err := json.Unmarshal(expected, &e); err != nil {
		return fmt.Errorf("failed to parse expected JSON: %w\nexpected: %s", err, string(expected))
	}
	if err := deepContains(a, e, "$"); err != nil {
		return fmt.Errorf("subset match failed: %w", err)
	}
	return nil
}

func deepEqual(actual, expected interface{}, path string) error {
	if expStr, ok := expected.(string); ok {
		if isPlaceholder(expStr) {
			return checkPlaceholder(expStr, actual, path)
		}
	}

	if actual == nil && expected == nil {
		return nil
	}
	if actual == nil {
		return fmt.Errorf("%s: expected %v but got nil", path, expected)
	}
	if expected == nil {
		return fmt.Errorf("%s: expected nil but got %v", path, actual)
	}

	av := reflect.ValueOf(actual)
	ev := reflect.ValueOf(expected)

	if av.Kind() != ev.Kind() {
		return fmt.Errorf("%s: type mismatch: expected %s but got %s", path, ev.Kind(), av.Kind())
	}

	switch av.Kind() {
	case reflect.Map:
		if err := deepEqualMap(actual, expected, path, true); err != nil {
			return err
		}
	case reflect.Slice:
		if err := deepEqualSlice(actual, expected, path, true); err != nil {
			return err
		}
	case reflect.Float64:
		if av.Float() != ev.Float() {
			return fmt.Errorf("%s: expected %v but got %v", path, ev.Float(), av.Float())
		}
	case reflect.String:
		if av.String() != ev.String() {
			return fmt.Errorf("%s: expected %q but got %q", path, ev.String(), av.String())
		}
	case reflect.Bool:
		if av.Bool() != ev.Bool() {
			return fmt.Errorf("%s: expected %v but got %v", path, ev.Bool(), av.Bool())
		}
	default:
		return fmt.Errorf("%s: unsupported type %s", path, av.Kind())
	}
	return nil
}

func deepContains(actual, expected interface{}, path string) error {
	if expStr, ok := expected.(string); ok {
		if isPlaceholder(expStr) {
			return checkPlaceholder(expStr, actual, path)
		}
	}

	if expected == nil {
		return nil
	}
	if actual == nil {
		return fmt.Errorf("%s: expected %v but got nil", path, expected)
	}

	av := reflect.ValueOf(actual)
	ev := reflect.ValueOf(expected)

	if av.Kind() != ev.Kind() {
		return fmt.Errorf("%s: type mismatch: expected %s but got %s", path, ev.Kind(), av.Kind())
	}

	switch av.Kind() {
	case reflect.Map:
		if err := deepEqualMap(actual, expected, path, false); err != nil {
			return err
		}
	case reflect.Slice:
		if err := deepEqualSlice(actual, expected, path, false); err != nil {
			return err
		}
	case reflect.Float64:
		if av.Float() != ev.Float() {
			return fmt.Errorf("%s: expected %v but got %v", path, ev.Float(), av.Float())
		}
	case reflect.String:
		if av.String() != ev.String() {
			return fmt.Errorf("%s: expected %q but got %q", path, ev.String(), av.String())
		}
	case reflect.Bool:
		if av.Bool() != ev.Bool() {
			return fmt.Errorf("%s: expected %v but got %v", path, ev.Bool(), av.Bool())
		}
	default:
		return fmt.Errorf("%s: unsupported type %s", path, av.Kind())
	}
	return nil
}

func deepEqualMap(actual, expected interface{}, path string, exact bool) error {
	am := actual.(map[string]interface{})
	em := expected.(map[string]interface{})

	for key, expVal := range em {
		actVal, ok := am[key]
		if !ok {
			return fmt.Errorf("%s.%s: missing key in actual", path, key)
		}
		var err error
		if exact {
			err = deepEqual(actVal, expVal, path+"."+key)
		} else {
			err = deepContains(actVal, expVal, path+"."+key)
		}
		if err != nil {
			return err
		}
	}

	if exact {
		for key := range am {
			if _, ok := em[key]; !ok {
				return fmt.Errorf("%s.%s: unexpected key in actual", path, key)
			}
		}
	}
	return nil
}

func deepEqualSlice(actual, expected interface{}, path string, exact bool) error {
	as := actual.([]interface{})
	es := expected.([]interface{})

	if exact {
		if len(as) != len(es) {
			return fmt.Errorf("%s: array length mismatch: expected %d but got %d", path, len(es), len(as))
		}
		for i, ev := range es {
			if err := deepEqual(as[i], ev, fmt.Sprintf("%s[%d]", path, i)); err != nil {
				return err
			}
		}
	} else {
		used := make([]bool, len(as))
		for ei, ev := range es {
			found := false
			for ai, av := range as {
				if used[ai] {
					continue
				}
				if deepContains(av, ev, "") == nil {
					used[ai] = true
					found = true
					break
				}
			}
			if !found {
				expJSON, _ := json.Marshal(ev)
				return fmt.Errorf("%s[%d]: no match found for expected element %s", path, ei, string(expJSON))
			}
		}
	}
	return nil
}

func isPlaceholder(s string) bool {
	if len(s) < 4 {
		return false
	}
	return s[0] == '<' && s[len(s)-1] == '>'
}

func checkPlaceholder(placeholder string, actual interface{}, path string) error {
	switch placeholder {
	case "<any>":
		return nil
	case "<primary_user_id>", "<second_user_id>":
		if actual == nil {
			return fmt.Errorf("%s: expected %s but got nil", path, placeholder)
		}
		s, ok := actual.(string)
		if !ok {
			return fmt.Errorf("%s: expected %s but got %T", path, placeholder, actual)
		}
		if s == "" {
			return fmt.Errorf("%s: expected %s but got empty string", path, placeholder)
		}
		return nil
	case "<any-string>":
		if actual == nil {
			return fmt.Errorf("%s: expected <any-string> but got nil", path)
		}
		s, ok := actual.(string)
		if !ok {
			return fmt.Errorf("%s: expected <any-string> but got %T", path, actual)
		}
		if s == "" {
			return fmt.Errorf("%s: expected <any-string> but got empty string", path)
		}
		return nil
	case "<any-number>":
		if actual == nil {
			return fmt.Errorf("%s: expected <any-number> but got nil", path)
		}
		if _, ok := actual.(float64); !ok {
			return fmt.Errorf("%s: expected <any-number> but got %T", path, actual)
		}
		return nil
	case "<present>":
		return nil
	default:
		return fmt.Errorf("%s: unknown placeholder %q", path, placeholder)
	}
}
