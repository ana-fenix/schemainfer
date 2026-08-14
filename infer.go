package main

import (
	"encoding/json"
	"sort"
)

type schema map[string]any

func inferRecords(records []any) schema {
	var out schema
	for _, rec := range records {
		out = mergeSchema(out, inferValue(rec))
	}
	if out == nil {
		return schema{"type": "object"}
	}
	return out
}

func inferValue(v any) schema {
	switch x := v.(type) {
	case nil:
		return schema{"type": "null"}
	case bool:
		return schema{"type": "boolean"}
	case string:
		return schema{"type": "string"}
	case json.Number:
		return inferNumber(x)
	case []any:
		s := schema{"type": "array"}
		var items schema
		for _, item := range x {
			items = mergeSchema(items, inferValue(item))
		}
		if items != nil {
			s["items"] = items
		}
		return s
	case map[string]any:
		return inferObject(x)
	default:
		return schema{}
	}
}

func inferObject(obj map[string]any) schema {
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	props := make(map[string]any, len(obj))
	required := make([]string, 0, len(obj))
	for _, k := range keys {
		props[k] = inferValue(obj[k])
		required = append(required, k)
	}
	return schema{
		"type":       "object",
		"properties": props,
		"required":   required,
	}
}

func inferNumber(n json.Number) schema {
	if _, err := n.Int64(); err == nil {
		return schema{"type": "integer"}
	}
	return schema{"type": "number"}
}

func mergeSchema(a, b schema) schema {
	if len(a) == 0 {
		return b
	}
	if len(b) == 0 {
		return a
	}
	at, aok := a["type"].(string)
	bt, bok := b["type"].(string)
	if aok && bok {
		if (at == "integer" && bt == "number") || (at == "number" && bt == "integer") {
			return schema{"type": "number"}
		}
		if at == bt {
			switch at {
			case "object":
				return mergeObject(a, b)
			case "array":
				return mergeArray(a, b)
			default:
				return a
			}
		}
	}
	return schema{"anyOf": dedupeSchemas([]schema{a, b})}
}

func mergeObject(a, b schema) schema {
	aprops := objectProperties(a)
	bprops := objectProperties(b)
	props := make(map[string]any, len(aprops)+len(bprops))
	for k, v := range aprops {
		props[k] = v
	}
	for k, v := range bprops {
		if av, ok := props[k]; ok {
			props[k] = mergeSchema(asSchema(av), asSchema(v))
		} else {
			props[k] = v
		}
	}
	areq := stringSet(a["required"])
	breq := stringSet(b["required"])
	req := make([]string, 0, len(areq))
	for k := range areq {
		if breq[k] {
			req = append(req, k)
		}
	}
	sort.Strings(req)
	return schema{"type": "object", "properties": props, "required": req}
}

func mergeArray(a, b schema) schema {
	out := schema{"type": "array"}
	ai, aok := a["items"]
	bi, bok := b["items"]
	switch {
	case aok && bok:
		out["items"] = mergeSchema(asSchema(ai), asSchema(bi))
	case aok:
		out["items"] = ai
	case bok:
		out["items"] = bi
	}
	return out
}

func objectProperties(s schema) map[string]any {
	props, _ := s["properties"].(map[string]any)
	return props
}

func asSchema(v any) schema {
	s, _ := v.(schema)
	return s
}

func stringSet(v any) map[string]bool {
	out := map[string]bool{}
	switch x := v.(type) {
	case []string:
		for _, s := range x {
			out[s] = true
		}
	case []any:
		for _, e := range x {
			if s, ok := e.(string); ok {
				out[s] = true
			}
		}
	}
	return out
}

func dedupeSchemas(in []schema) []schema {
	seen := map[string]bool{}
	out := make([]schema, 0, len(in))
	for _, s := range in {
		if len(s) == 0 {
			continue
		}
		b, err := json.Marshal(s)
		if err != nil {
			continue
		}
		key := string(b)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, s)
	}
	return out
}
