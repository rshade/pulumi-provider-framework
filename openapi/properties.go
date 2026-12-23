package openapi

import (
	"context"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/common/util/logging"
)

// FilterReadOnlyProperties recursively removes properties from the inputs map
// that are marked as read-only in the OpenAPI doc.
func FilterReadOnlyProperties(ctx context.Context, doc openapi3.Schema, inputs resource.PropertyMap, discriminatedValue *string) {
	schema := &doc
	if doc.Properties == nil && doc.Discriminator != nil && discriminatedValue != nil {
		mapping := doc.Discriminator.Mapping[*discriminatedValue]
		for _, variant := range doc.OneOf {
			if variant.Ref == mapping.Ref {
				schema = variant.Value
				break
			}
		}
	}

	for k, v := range inputs {
		propKey := string(k)

		logging.V(3).Infof("FilterReadOnlyProperties: checking if %s is a read-only property", k)

		// Don't add the id property to the inputs since it is always provider-assigned
		// and is considered read-only always.
		if propKey == "id" {
			logging.V(3).Info("FilterReadOnlyProperties: deleting id property")
			delete(inputs, k)
			continue
		}

		propSchema := findProperty(*schema, propKey)
		recurse := schema != &doc
		if propSchema == nil {
			additional := schema.AdditionalProperties
			switch {
			case additional.Schema != nil:
				propSchema = additional.Schema
				recurse = true
			case additional.Has != nil:
				if *additional.Has {
					continue
				}
			case schema.Properties == nil && schema.Discriminator == nil && schema.AllOf == nil:
				if !schema.ReadOnly {
					continue
				}
			}
		}

		if propSchema == nil || propSchema.Value.ReadOnly {
			logging.V(3).Infof("FilterReadOnlyProperties: deleting %s", k)
			delete(inputs, k)
			continue
		}

		if v.IsObject() && (recurse || propSchema.Value.Discriminator != nil) {
			var dv *string
			if d := propSchema.Value.Discriminator; d != nil {
				if value := inputs[resource.PropertyKey(d.PropertyName)]; value.IsString() {
					name := value.StringValue()
					dv = &name
				}
			}
			FilterReadOnlyProperties(ctx, *propSchema.Value, v.ObjectValue(), dv)
		}
	}
}

// findProperty returns the schema of a property declared directly in
// schema or in one of the schemas it is composed of, or nil.
func findProperty(schema openapi3.Schema, name string) *openapi3.SchemaRef {
	if prop, ok := schema.Properties[name]; ok {
		return prop
	}

	for _, part := range schema.AllOf {
		if prop := findProperty(*part.Value, name); prop != nil {
			return prop
		}
	}

	return nil
}
