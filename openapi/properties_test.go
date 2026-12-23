package openapi

import (
	"context"
	_ "embed"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/assert"

	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/common/util/contract"
)

//go:embed testdata/render_openapi.yml
var renderOpenAPIEmbed string

func TestFilterReadOnlyProperties(t *testing.T) {
	ctx := context.Background()

	inputs := resource.NewPropertyMapFromMap(map[string]interface{}{
		"id":           "test-id",
		"autoDeploy":   "yes",
		"branch":       "main",
		"notifyOnFail": "default",
		"name":         "Test service",
		"repo":         "https://github.com/cloudy-sky-software/test-static-site",
		"type":         "static_site",
		"createdAt":    "2012-11-06T00:00:00",
		"updatedAt":    "2012-11-06T00:00:00",
		"serviceDetails": map[string]interface{}{
			"buildCommand":               "make render-build",
			"publishPath":                "public",
			"pullRequestPreviewsEnabled": "yes",
			"url":                        "https://someurl.onrender.com",
		},
	})

	doc := GetOpenAPISpec([]byte(renderOpenAPIEmbed))
	pathItem := doc.Paths.Find("/services")
	contract.Assertf(pathItem != nil, "/services was not found")

	requestBodySchema := *pathItem.Post.RequestBody.Value.Content.Get("application/json").Schema.Value
	dv := inputs[resource.PropertyKey(requestBodySchema.Discriminator.PropertyName)].StringValue()
	FilterReadOnlyProperties(ctx, requestBodySchema, inputs, &dv)

	assert.NotNil(t, inputs)

	inputsMap := inputs.Mappable()
	assert.Contains(t, inputsMap, "name")
	assert.Equal(t, "Test service", inputsMap["name"])

	assert.Contains(t, inputsMap, "autoDeploy")
	assert.Equal(t, "yes", inputsMap["autoDeploy"])

	assert.NotContains(t, inputsMap, "id")
	assert.NotContains(t, inputsMap, "createdAt")
	assert.NotContains(t, inputsMap, "updatedAt")
	assert.Contains(t, inputsMap, "serviceDetails")

	assert.True(t, inputs["serviceDetails"].IsObject())
	serviceDetails := inputs["serviceDetails"].ObjectValue().Mappable()

	assert.NotContains(t, serviceDetails, "url")

	assert.Contains(t, serviceDetails, "buildCommand")
	assert.Equal(t, "make render-build", serviceDetails["buildCommand"])

	assert.Contains(t, serviceDetails, "publishPath")
	assert.Equal(t, "public", serviceDetails["publishPath"])

	assert.Contains(t, serviceDetails, "pullRequestPreviewsEnabled")
	assert.Equal(t, "yes", serviceDetails["pullRequestPreviewsEnabled"])
}

func TestFilterReadOnlyPropertiesDropsObjects(t *testing.T) {
	const writableProp = "settings"

	object := openapi3.NewObjectSchema()
	readOnlyObject := openapi3.NewObjectSchema()
	readOnlyObject.ReadOnly = true

	schema := openapi3.Schema{
		Properties: openapi3.Schemas{
			writableProp: object.NewRef(),
			"status":     readOnlyObject.NewRef(),
		},
		AllOf: openapi3.SchemaRefs{
			openapi3.NewObjectSchema().WithProperty("inherited", object).NewRef(),
		},
	}

	value := map[string]interface{}{"key": "value"}
	inputs := resource.NewPropertyMapFromMap(map[string]interface{}{
		writableProp: value,
		"inherited":  value,
		"status":     value,
		"imageRef":   value,
	})

	FilterReadOnlyProperties(context.Background(), schema, inputs, nil)

	assert.Equal(t, map[string]interface{}{writableProp: value, "inherited": value}, inputs.Mappable())
}

func TestFilterReadOnlyPropertiesWritableObjects(t *testing.T) {
	status := openapi3.NewStringSchema()
	status.ReadOnly = true
	settings := openapi3.NewObjectSchema().WithProperty("name", openapi3.NewStringSchema()).WithProperty("status", status)
	variant := openapi3.NewObjectSchema().WithProperty("kind", openapi3.NewStringSchema())
	variant.AllOf = openapi3.SchemaRefs{openapi3.NewObjectSchema().WithProperty("settings", settings).NewRef()}
	const ref = "#/components/schemas/Service"
	kind := "service"

	for name, schema := range map[string]openapi3.Schema{
		"inherited": {
			Discriminator: &openapi3.Discriminator{PropertyName: "kind", Mapping: map[string]openapi3.MappingRef{kind: {Ref: ref}}},
			OneOf:         openapi3.SchemaRefs{{Ref: ref, Value: variant}},
		},
		"additional": {
			Properties:           variant.Properties,
			AdditionalProperties: openapi3.AdditionalProperties{Schema: settings.NewRef()},
		},
	} {
		t.Run(name, func(t *testing.T) {
			inputs := resource.NewPropertyMapFromMap(map[string]any{
				"kind":     kind,
				"settings": map[string]any{"name": "example", "status": "active"},
			})
			FilterReadOnlyProperties(context.Background(), schema, inputs, &kind)
			assert.Equal(t, map[string]any{"kind": kind, "settings": map[string]any{"name": "example"}}, inputs.Mappable())
		})
	}
}
