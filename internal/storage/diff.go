package storage

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
)

// DiffItemKind represents whether an item is added, removed, modified, or unchanged.
type DiffItemKind string

const (
	DiffAdded     DiffItemKind = "added"
	DiffRemoved   DiffItemKind = "removed"
	DiffModified  DiffItemKind = "modified"
	DiffUnchanged DiffItemKind = "unchanged"
)

// HeaderDiff reports header differences between two sessions.
type HeaderDiff struct {
	Name      string       `json:"name"`
	Kind      DiffItemKind `json:"kind"`
	ValueOld  string       `json:"valueOld,omitempty"`
	ValueNew  string       `json:"valueNew,omitempty"`
}

// BodyFieldDiff represents a difference in a JSON body field.
type BodyFieldDiff struct {
	Path     string       `json:"path"`
	Kind     DiffItemKind `json:"kind"`
	ValueOld interface{}  `json:"valueOld,omitempty"`
	ValueNew interface{}  `json:"valueNew,omitempty"`
}

// DiffReport aggregates all comparisons between session 1 (baseline/old) and session 2 (new).
type DiffReport struct {
	Session1ID   string          `json:"session1Id"`
	Session2ID   string          `json:"session2Id"`
	URL1         string          `json:"url1"`
	URL2         string          `json:"url2"`
	Method1      string          `json:"method1"`
	Method2      string          `json:"method2"`
	Status1      int             `json:"status1"`
	Status2      int             `json:"status2"`
	DurationMs1  int64           `json:"durationMs1"`
	DurationMs2  int64           `json:"durationMs2"`
	Size1        int64           `json:"size1"`
	Size2        int64           `json:"size2"`
	HeaderDiffs  []HeaderDiff    `json:"headerDiffs"`
	BodyDiffs    []BodyFieldDiff `json:"bodyDiffs"`
	RawBody1     string          `json:"rawBody1"`
	RawBody2     string          `json:"rawBody2"`
	IsJSON       bool            `json:"isJson"`
	TotalChanges int             `json:"totalChanges"`
}

// CompareSessions computes a detailed structural and payload diff between s1 and s2.
func CompareSessions(s1, s2 *Session) *DiffReport {
	report := &DiffReport{
		Session1ID:  s1.ID,
		Session2ID:  s2.ID,
		URL1:        s1.URL,
		URL2:        s2.URL,
		Method1:     s1.Method,
		Method2:     s2.Method,
		Status1:     s1.StatusCode,
		Status2:     s2.StatusCode,
		DurationMs1: s1.DurationMs,
		DurationMs2: s2.DurationMs,
		Size1:       s1.ResponseSize,
		Size2:       s2.ResponseSize,
		HeaderDiffs: make([]HeaderDiff, 0),
		BodyDiffs:   make([]BodyFieldDiff, 0),
		RawBody1:    s1.ResponseBodyStr,
		RawBody2:    s2.ResponseBodyStr,
	}

	if report.RawBody1 == "" && len(s1.ResponseBody) > 0 {
		report.RawBody1 = string(s1.ResponseBody)
	}
	if report.RawBody2 == "" && len(s2.ResponseBody) > 0 {
		report.RawBody2 = string(s2.ResponseBody)
	}

	// Compare Response Headers
	allHeaders := make(map[string]bool)
	for k := range s1.ResponseHeaders {
		allHeaders[k] = true
	}
	for k := range s2.ResponseHeaders {
		allHeaders[k] = true
	}

	sortedKeys := make([]string, 0, len(allHeaders))
	for k := range allHeaders {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Strings(sortedKeys)

	for _, k := range sortedKeys {
		v1 := s1.ResponseHeaders.Get(k)
		v2 := s2.ResponseHeaders.Get(k)

		if v1 == "" && v2 != "" {
			report.HeaderDiffs = append(report.HeaderDiffs, HeaderDiff{
				Name:     k,
				Kind:     DiffAdded,
				ValueNew: v2,
			})
			report.TotalChanges++
		} else if v1 != "" && v2 == "" {
			report.HeaderDiffs = append(report.HeaderDiffs, HeaderDiff{
				Name:     k,
				Kind:     DiffRemoved,
				ValueOld: v1,
			})
			report.TotalChanges++
		} else if v1 != v2 {
			report.HeaderDiffs = append(report.HeaderDiffs, HeaderDiff{
				Name:     k,
				Kind:     DiffModified,
				ValueOld: v1,
				ValueNew: v2,
			})
			report.TotalChanges++
		}
	}

	// Compare JSON Bodies
	var json1, json2 interface{}
	err1 := json.Unmarshal([]byte(report.RawBody1), &json1)
	err2 := json.Unmarshal([]byte(report.RawBody2), &json2)

	if err1 == nil && err2 == nil && report.RawBody1 != "" && report.RawBody2 != "" {
		report.IsJSON = true
		diffJSON("", json1, json2, &report.BodyDiffs)
		report.TotalChanges += len(report.BodyDiffs)
	} else if report.RawBody1 != report.RawBody2 {
		report.IsJSON = false
		report.BodyDiffs = append(report.BodyDiffs, BodyFieldDiff{
			Path:     "$root",
			Kind:     DiffModified,
			ValueOld: report.RawBody1,
			ValueNew: report.RawBody2,
		})
		report.TotalChanges++
	}

	return report
}

func diffJSON(path string, val1, val2 interface{}, diffs *[]BodyFieldDiff) {
	if val1 == nil && val2 == nil {
		return
	}

	if val1 == nil && val2 != nil {
		*diffs = append(*diffs, BodyFieldDiff{
			Path:     path,
			Kind:     DiffAdded,
			ValueNew: val2,
		})
		return
	}

	if val1 != nil && val2 == nil {
		*diffs = append(*diffs, BodyFieldDiff{
			Path:     path,
			Kind:     DiffRemoved,
			ValueOld: val1,
		})
		return
	}

	t1 := reflect.TypeOf(val1)
	t2 := reflect.TypeOf(val2)
	if t1 != t2 {
		*diffs = append(*diffs, BodyFieldDiff{
			Path:     path,
			Kind:     DiffModified,
			ValueOld: val1,
			ValueNew: val2,
		})
		return
	}

	switch v1 := val1.(type) {
	case map[string]interface{}:
		v2 := val2.(map[string]interface{})
		keys := make(map[string]bool)
		for k := range v1 {
			keys[k] = true
		}
		for k := range v2 {
			keys[k] = true
		}

		sorted := make([]string, 0, len(keys))
		for k := range keys {
			sorted = append(sorted, k)
		}
		sort.Strings(sorted)

		for _, k := range sorted {
			fieldPath := k
			if path != "" {
				fieldPath = fmt.Sprintf("%s.%s", path, k)
			}
			valA, inA := v1[k]
			valB, inB := v2[k]

			if inA && !inB {
				*diffs = append(*diffs, BodyFieldDiff{
					Path:     fieldPath,
					Kind:     DiffRemoved,
					ValueOld: valA,
				})
			} else if !inA && inB {
				*diffs = append(*diffs, BodyFieldDiff{
					Path:     fieldPath,
					Kind:     DiffAdded,
					ValueNew: valB,
				})
			} else {
				diffJSON(fieldPath, valA, valB, diffs)
			}
		}

	case []interface{}:
		v2 := val2.([]interface{})
		maxLen := len(v1)
		if len(v2) > maxLen {
			maxLen = len(v2)
		}

		for i := 0; i < maxLen; i++ {
			elemPath := fmt.Sprintf("%s[%d]", path, i)
			if i >= len(v1) {
				*diffs = append(*diffs, BodyFieldDiff{
					Path:     elemPath,
					Kind:     DiffAdded,
					ValueNew: v2[i],
				})
			} else if i >= len(v2) {
				*diffs = append(*diffs, BodyFieldDiff{
					Path:     elemPath,
					Kind:     DiffRemoved,
					ValueOld: v1[i],
				})
			} else {
				diffJSON(elemPath, v1[i], v2[i], diffs)
			}
		}

	default:
		if !reflect.DeepEqual(val1, val2) {
			*diffs = append(*diffs, BodyFieldDiff{
				Path:     path,
				Kind:     DiffModified,
				ValueOld: val1,
				ValueNew: val2,
			})
		}
	}
}
