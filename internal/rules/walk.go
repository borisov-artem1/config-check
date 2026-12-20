package rules

import (
	"fmt"
	"sort"
	"strings"
)

type Node struct {
	Path      string
	Key       string
	Value     any
	Ancestors []string
}

func Walk(root any, fn func(Node)) {
	walk(root, nil, "", fn)
}

func walk(node any, path []string, key string, fn func(Node)) {
	switch v := node.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, k := range keys {
			childPath := appendPath(path, k)
			fn(Node{
				Path:      strings.Join(childPath, "."),
				Key:       k,
				Value:     v[k],
				Ancestors: append([]string(nil), path...),
			})
			walk(v[k], childPath, k, fn)
		}

	case []any:
		for i, item := range v {
			childPath := appendPath(path, fmt.Sprintf("[%d]", i))
			fn(Node{
				Path:      strings.Join(childPath, "."),
				Key:       key,
				Value:     item,
				Ancestors: append([]string(nil), path...),
			})
			walk(item, childPath, key, fn)
		}
	}
}

func appendPath(path []string, elem string) []string {
	out := make([]string, len(path)+1)
	copy(out, path)
	out[len(path)] = elem
	return out
}
