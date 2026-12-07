package exporters

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
)

// propsOrder is the order in which the export metadata (pagination info)
// is written after the results.
var propsOrder = []string{"totalCount", "hasMore", "nextCursor", "page", "offset", "limit"}

// WriteProps writes props as comma-separated JSON object members, e.g.
// `"totalCount":1200,"hasMore":true`. Keys in propsOrder come first, in that
// order, and any other keys follow sorted by name, so the output is the same
// for every request.
func WriteProps(w io.Writer, props map[string]any) error {
	keys := make([]string, 0, len(props))
	for _, k := range propsOrder {
		if _, ok := props[k]; ok {
			keys = append(keys, k)
		}
	}
	var rest []string
	for k := range props {
		if !slices.Contains(propsOrder, k) {
			rest = append(rest, k)
		}
	}
	slices.Sort(rest)
	keys = append(keys, rest...)

	for i, key := range keys {
		valueBytes, err := json.Marshal(props[key])
		if err != nil {
			return err
		}

		if i > 0 {
			if _, err := w.Write([]byte(",")); err != nil {
				return err
			}
		}

		if _, err := fmt.Fprintf(w, `"%s":%s`, key, valueBytes); err != nil {
			return err
		}
	}

	return nil
}
