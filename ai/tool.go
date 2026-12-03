package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"strconv"
	"strings"

	"github.com/tmc/langchaingo/llms"
	"go.laravel.com/db"
	"go.laravel.com/validation"
)

// Tool pairs the schema the model sees with the Go function that runs it...
type Tool struct {
	Definition llms.Tool
	lookups    map[string]Lookup
	call       func(ctx context.Context, values map[string]any) (any, error)
}

// Lookup finds the records whose name matches what the model sent in place of an ID.
type Lookup func(ctx context.Context, name string) ([]Match, error)

type Match struct {
	ID    int64
	Label string
}

// sentinels are what models send in an optional filter when they mean "no filter"...
var sentinels = map[string]bool{"": true, "all": true, "any": true, "none": true, "null": true, "*": true}

// wildcards are the sentinels that can't be real text, so they're also dropped from optional text filters like a status...
var wildcards = map[string]bool{"all": true, "any": true, "*": true}

// NewTool decodes and validates the model's JSON arguments into In before calling run.
// Invalid input goes back to the model as {"validation_errors": …} so it can fix itself...
func NewTool[In any](name, description string, parameters map[string]any, run func(context.Context, In) (any, error)) Tool {
	required := map[string]bool{}
	if names, ok := parameters["required"].([]string); ok {
		for _, field := range names {
			required[field] = true
		}
	}

	return Tool{
		Definition: llms.Tool{
			Type:     "function",
			Function: &llms.FunctionDefinition{Name: name, Description: description, Parameters: parameters},
		},
		call: func(ctx context.Context, values map[string]any) (any, error) {
			coerce[In](values, required)

			encoded, err := json.Marshal(values)
			if err != nil {
				return nil, fmt.Errorf("invalid arguments: %w", err)
			}

			var in In
			if err := json.Unmarshal(encoded, &in); err != nil {
				if typeErr, ok := errors.AsType[*json.UnmarshalTypeError](err); ok && typeErr.Field != "" {
					return invalid(typeErr.Field, "must be "+describe(typeErr.Type.Kind())), nil
				}

				return nil, fmt.Errorf("invalid arguments: %w", err)
			}

			if errs, err := validation.Validate(ctx, &in); err != nil {
				return nil, err
			} else if len(errs) > 0 {
				return map[string]any{"validation_errors": errs}, nil
			}

			return run(ctx, in)
		},
	}
}

// WithLookup lets the model pass a name where field expects an ID, such as
// {"project_id": "Infra"}: lookup turns it into the ID, or explains why it can't...
func (t Tool) WithLookup(field string, lookup Lookup) Tool {
	lookups := maps.Clone(t.lookups)
	if lookups == nil {
		lookups = map[string]Lookup{}
	}
	lookups[field] = lookup
	t.lookups = lookups

	return t
}

func (t Tool) Run(ctx context.Context, arguments string) (any, error) {
	values := map[string]any{}
	if strings.TrimSpace(arguments) != "" {
		if err := json.Unmarshal([]byte(arguments), &values); err != nil {
			return nil, fmt.Errorf("invalid arguments: %w", err)
		}
	}

	for field, lookup := range t.lookups {
		name, ok := values[field].(string)
		name = strings.TrimSpace(name)
		if !ok || sentinels[strings.ToLower(name)] || isInteger(name) {
			continue
		}

		matches, err := lookup(ctx, name)
		if err != nil {
			return nil, err
		}

		switch len(matches) {
		case 0:
			return invalid(field, fmt.Sprintf("nothing named %q was found; use a list tool to see the options", name)), nil
		case 1:
			values[field] = matches[0].ID
		default:
			labels := make([]string, len(matches))
			for i, match := range matches {
				labels[i] = fmt.Sprintf("%s (ID %d)", match.Label, match.ID)
			}
			return invalid(field, fmt.Sprintf("%q matches %s; ask the user which one", name, strings.Join(labels, ", "))), nil
		}
	}

	return t.call(ctx, values)
}

func Schema(properties map[string]any, required ...string) map[string]any {
	if properties == nil {
		properties = map[string]any{}
	}
	if required == nil {
		required = []string{}
	}

	return map[string]any{"type": "object", "properties": properties, "required": required}
}

func Prop(kind, description string) map[string]any {
	return map[string]any{"type": kind, "description": description}
}

func Enum[T any](description string, values []T) map[string]any {
	return map[string]any{"type": "string", "enum": values, "description": description}
}

func invalid(field, message string) map[string]any {
	return map[string]any{"validation_errors": map[string][]string{field: {message}}}
}

func describe(kind reflect.Kind) string {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "a number (an ID); use a list tool to look it up"
	case reflect.Float32, reflect.Float64:
		return "a number"
	case reflect.Bool:
		return "true or false"
	default:
		return "a " + kind.String()
	}
}

func isInteger(text string) bool {
	_, err := strconv.ParseInt(text, 10, 64)

	return err == nil
}

func isNotFound(err error) bool {
	_, ok := errors.AsType[*db.NotFoundError](err)

	return ok
}

// coerce fixes values smaller models send as strings, such as {"project_id": "3"} or
// {"overdue": "true"}, by converting them to the type of In's matching field, and drops
// optional filters sent as "all" or "any". Anything else is left for decoding to report...
func coerce[In any](values map[string]any, required map[string]bool) {
	fields := reflect.TypeFor[In]()
	if fields.Kind() != reflect.Struct {
		return
	}

	for i := range fields.NumField() {
		field := fields.Field(i)
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		text, ok := values[name].(string)
		if name == "" || !ok {
			continue
		}

		kind := field.Type.Kind()
		if kind == reflect.Pointer {
			kind = field.Type.Elem().Kind()
		}
		if kind == reflect.Struct {
			continue
		}

		text = strings.TrimSpace(text)
		if kind == reflect.String {
			if !required[name] && wildcards[strings.ToLower(text)] {
				delete(values, name)
			}
			continue
		}
		if sentinels[strings.ToLower(text)] && !required[name] {
			delete(values, name)
			continue
		}

		switch kind {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if n, err := strconv.ParseInt(text, 10, 64); err == nil {
				values[name] = n
			}
		case reflect.Float32, reflect.Float64:
			if n, err := strconv.ParseFloat(text, 64); err == nil {
				values[name] = n
			}
		case reflect.Bool:
			if b, err := strconv.ParseBool(text); err == nil {
				values[name] = b
			}
		}
	}
}
