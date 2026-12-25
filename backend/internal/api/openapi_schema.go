package api

import (
	"backend/dto"
	"reflect"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// schemaRegistry builds OpenAPI schemas from the DTO types, so the documented
// fields and limits always match what the API accepts and returns.
type schemaRegistry map[string]fiber.Map

var (
	timestampType = reflect.TypeFor[dto.Timestamp]()
	dateType      = reflect.TypeFor[dto.Date]()
)

func (r schemaRegistry) of(value any) fiber.Map {
	return r.forType(reflect.TypeOf(value))
}

func (r schemaRegistry) forType(t reflect.Type) fiber.Map {
	switch {
	case t == timestampType:
		return fiber.Map{"type": "string", "format": "date-time", "nullable": true}
	case t == dateType:
		return fiber.Map{"type": "string", "format": "date", "nullable": true}
	}
	switch t.Kind() {
	case reflect.String:
		return fiber.Map{"type": "string"}
	case reflect.Int:
		return fiber.Map{"type": "integer"}
	case reflect.Bool:
		return fiber.Map{"type": "boolean"}
	case reflect.Slice:
		return fiber.Map{"type": "array", "items": r.forType(t.Elem())}
	case reflect.Struct:
		return r.reference(t)
	default:
		panic("openapi: unsupported type " + t.String())
	}
}

func (r schemaRegistry) reference(t reflect.Type) fiber.Map {
	name := schemaName(t)
	if _, known := r[name]; !known {
		schema := fiber.Map{"type": "object"}
		r[name] = schema
		properties := fiber.Map{}
		var required []string
		for _, field := range reflect.VisibleFields(t) {
			property, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if field.Anonymous || property == "" || property == "-" {
				continue
			}
			fieldSchema := r.forType(field.Type)
			if applyRules(fieldSchema, field.Tag.Get("validate")) {
				required = append(required, property)
			}
			properties[property] = fieldSchema
		}
		schema["properties"] = properties
		if len(required) > 0 {
			schema["required"] = required
		}
	}
	return fiber.Map{"$ref": "#/components/schemas/" + name}
}

// applyRules copies validator rules to the schema and reports whether the field
// is required.
func applyRules(schema fiber.Map, rules string) bool {
	required := false
	for rule := range strings.SplitSeq(rules, ",") {
		name, param, _ := strings.Cut(rule, "=")
		switch name {
		case "required":
			required = true
		case "email", "uuid":
			schema["format"] = name
		case "oneof":
			schema["enum"] = strings.Fields(param)
		case "min", "max":
			if limit, err := strconv.Atoi(param); err == nil {
				schema[limitKeyword(schema["type"], name)] = limit
			}
		}
	}
	return required
}

func limitKeyword(schemaType any, rule string) string {
	switch schemaType {
	case "string":
		return rule + "Length"
	case "array":
		return rule + "Items"
	default:
		return rule + "imum"
	}
}

// schemaName turns PaginatedResponse[backend/dto.UserData] into
// PaginatedUserData, because component names cannot contain brackets.
func schemaName(t reflect.Type) string {
	base, argument, generic := strings.Cut(t.Name(), "[")
	if !generic {
		return base
	}
	argument = strings.TrimSuffix(argument, "]")
	return strings.TrimSuffix(base, "Response") + argument[strings.LastIndex(argument, ".")+1:]
}
