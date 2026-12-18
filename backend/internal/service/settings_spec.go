package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"

	"sps/internal/httpx"
)

// numField is one numeric field of a settings key.
type numField struct {
	name     string
	min, max float64
	integer  bool
}

// settingSpec describes the value of one settings key: a flat object of numbers plus a cross-field rule.
type settingSpec struct {
	fields []numField
	cross  func(v map[string]float64) (field, code string) // "" when the values are consistent
}

// settingSpecs is the single definition of the numeric settings. Reading (LoadConfig) and writing
// (PUT /dean/settings/{key}) both go through validateSetting, so a value the dean can save is a value the
// formulas can load.
var settingSpecs = map[string]settingSpec{
	"score_weights": {
		fields: []numField{{name: "rk1", max: 1}, {name: "rk2", max: 1}, {name: "exam", max: 1}},
		cross: func(v map[string]float64) (string, string) {
			if math.Abs(v["rk1"]+v["rk2"]+v["exam"]-1) > 1e-6 {
				return "", "invalid" // the weights must sum to 1
			}
			return "", ""
		},
	},
	"risk": {
		fields: []numField{
			{name: "gpa_low", max: 10},
			{name: "att_low", max: 100},
			{name: "att_warn", max: 100},
			{name: "debt_below", max: 100, integer: true},
		},
		cross: func(v map[string]float64) (string, string) {
			if v["att_low"] > v["att_warn"] {
				return "att_low", "out_of_range" // the risk threshold cannot be above the warning one
			}
			return "", ""
		},
	},
	"rating": {
		fields: []numField{{name: "bonus_max", max: 10}, {name: "points_cap", min: 1, max: 10000, integer: true}},
	},
	// Cut-offs of the ML risk probability: at or above `medium` the level is MEDIUM, at or above `high` HIGH.
	"risk_ml": {
		fields: []numField{{name: "medium", min: 0.01, max: 0.99}, {name: "high", min: 0.01, max: 0.99}},
		cross: func(v map[string]float64) (string, string) {
			if v["medium"] >= v["high"] {
				return "medium", "out_of_range" // MEDIUM must start below HIGH
			}
			return "", ""
		},
	},
	// Event recommendations: a subject is "strong" from `strong_min` points, at most `limit` events are shown.
	"recommend": {
		fields: []numField{{name: "strong_min", min: 1, max: 100}, {name: "limit", min: 1, max: 20, integer: true}},
	},
}

// stringSettings lists the settings whose value is one of a fixed set of strings.
var stringSettings = map[string][]string{
	"risk_method": {"RULES", "ML"},
}

// readStringSetting parses and checks the stored value of a string setting (a bad value is a server fault).
func readStringSetting(raw map[string][]byte, key string) (string, error) {
	b, ok := raw[key]
	if !ok {
		return "", fmt.Errorf("setting %q is missing", key)
	}
	var v string
	if err := json.Unmarshal(b, &v); err != nil {
		return "", fmt.Errorf("setting %q: %w", key, err)
	}
	if !validString(key, v) {
		return "", fmt.Errorf("setting %q is invalid: %q", key, v)
	}
	return v, nil
}

func validString(key, v string) bool {
	for _, a := range stringSettings[key] {
		if a == v {
			return true
		}
	}
	return false
}

// SettingKeys lists the keys the dean may edit, sorted.
func SettingKeys() []string {
	keys := make([]string, 0, len(settingSpecs))
	for k := range settingSpecs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// validateSetting checks a decoded value against the spec of its key. Missing fields are `required`, extra
// ones `invalid`, a wrong number `out_of_range`. The field names are prefixed with `value.` in the result,
// the prefix of the PUT body; the cross-field rule is reported on its field, or on `value` itself.
func validateSetting(key string, v map[string]float64) error {
	spec, ok := settingSpecs[key]
	if !ok {
		return httpx.ErrNotFound
	}
	fields := map[string]string{}
	known := map[string]bool{}
	for _, f := range spec.fields {
		known[f.name] = true
		x, present := v[f.name]
		switch {
		case !present:
			fields["value."+f.name] = "required"
		case math.IsNaN(x) || math.IsInf(x, 0) || x < f.min || x > f.max:
			fields["value."+f.name] = "out_of_range"
		case f.integer && x != math.Trunc(x):
			fields["value."+f.name] = "invalid"
		}
	}
	for name := range v {
		if !known[name] {
			fields["value."+name] = "invalid"
		}
	}
	if len(fields) == 0 && spec.cross != nil {
		if field, code := spec.cross(v); code != "" {
			path := "value"
			if field != "" {
				path += "." + field
			}
			fields[path] = code
		}
	}
	if len(fields) > 0 {
		return httpx.ErrValidation{Fields: fields}
	}
	return nil
}

// readSetting parses and validates the stored value of a key. A missing or invalid value is an error: a
// threshold must never silently become 0, which would switch a rule off.
func readSetting(raw map[string][]byte, key string) (map[string]float64, error) {
	b, ok := raw[key]
	if !ok {
		return nil, fmt.Errorf("setting %q is missing", key)
	}
	var v map[string]float64
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, fmt.Errorf("setting %q: %w", key, err)
	}
	if err := validateSetting(key, v); err != nil {
		// Not wrapped: a bad stored value is a server fault (500), not a validation error of the request.
		var ve httpx.ErrValidation
		if errors.As(err, &ve) {
			return nil, fmt.Errorf("setting %q is invalid: %v", key, ve.Fields)
		}
		return nil, fmt.Errorf("setting %q is invalid: %v", key, err)
	}
	return v, nil
}
