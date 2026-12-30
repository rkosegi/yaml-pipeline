/*
Copyright 2026 Richard Kosegi

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package pipeline

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/rkosegi/yaml-toolkit/dom"
	"github.com/stretchr/testify/assert"
)

const testJsonSchema = `{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "title": "Person",
  "properties": {
    "name": { "type": "string" },
    "age": { "type": "integer", "minimum": 0 }
  },
  "required": ["name"]
}`

func writeTempSchema(t *testing.T, content string) string {
	fname := filepath.Join(t.TempDir(), "schema.json")
	assert.NoError(t, os.WriteFile(fname, []byte(content), 0o644))
	return fname
}

func TestJsonSchemaOpDo(t *testing.T) {
	op := &JsonSchemaOpSpec{
		File:    *makeVal(writeTempSchema(t, testJsonSchema)),
		StoreTo: *makeVal("Result"),
	}
	d := dom.ContainerNode()
	assert.NoError(t, op.Do(newMockActBuilder().data(d).build()))
	res := d.Get(pp.MustParse("Result"))
	assert.NotNil(t, res)
	assert.True(t, res.IsContainer())
	assert.Equal(t, "Person", d.Get(pp.MustParse("Result.title")).AsLeaf().Value())
	assert.Equal(t, "object", d.Get(pp.MustParse("Result.type")).AsLeaf().Value())
	assert.Equal(t, "name", d.Get(pp.MustParse("Result.required[0]")).AsLeaf().Value())
	assert.Equal(t, "string", d.Get(pp.MustParse("Result.properties.name.type")).AsLeaf().Value())
	assert.Equal(t, "integer", d.Get(pp.MustParse("Result.properties.age.type")).AsLeaf().Value())
	assert.Equal(t, float64(0), d.Get(pp.MustParse("Result.properties.age.minimum")).AsLeaf().Value())
}

func TestJsonSchemaOpDoFileRef(t *testing.T) {
	d := dom.ContainerNode()
	d.Set(pp.MustParse("Config.SchemaFile"), dom.LeafNode(writeTempSchema(t, testJsonSchema)))
	op := &JsonSchemaOpSpec{
		File:    ValOrRef{Ref: "Config.SchemaFile", isRef: true},
		StoreTo: *makeVal("Out.Schema"),
	}
	assert.NoError(t, op.Do(newMockActBuilder().data(d).build()))
	assert.Equal(t, "Person", d.Get(pp.MustParse("Out.Schema.title")).AsLeaf().Value())
}

func TestJsonSchemaOpDoTemplatedStoreTo(t *testing.T) {
	d := dom.ContainerNode()
	d.Set(pp.MustParse("Target"), dom.LeafNode("Templated"))
	op := &JsonSchemaOpSpec{
		File:    *makeVal(writeTempSchema(t, testJsonSchema)),
		StoreTo: *makeVal("{{ .Target }}.Schema"),
	}
	assert.NoError(t, op.Do(newMockActBuilder().data(d).build()))
	assert.Equal(t, "Person", d.Get(pp.MustParse("Templated.Schema.title")).AsLeaf().Value())
}

func TestJsonSchemaOpDoNonExistentFile(t *testing.T) {
	op := &JsonSchemaOpSpec{
		File:    *makeVal(filepath.Join(t.TempDir(), "does-not-exist.json")),
		StoreTo: *makeVal("Result"),
	}
	d := dom.ContainerNode()
	assert.Error(t, op.Do(newMockActBuilder().data(d).build()))
	assert.Nil(t, d.Get(pp.MustParse("Result")))
}

func TestJsonSchemaOpDoInvalidSchema(t *testing.T) {
	op := &JsonSchemaOpSpec{
		File:    *makeVal(writeTempSchema(t, `{ this is not json`)),
		StoreTo: *makeVal("Result"),
	}
	d := dom.ContainerNode()
	assert.Error(t, op.Do(newMockActBuilder().data(d).build()))
	assert.Nil(t, d.Get(pp.MustParse("Result")))
}

func TestJsonSchemaOpDoUnmarshalFails(t *testing.T) {
	// schema compiler accepts number out of float64 range, but json.Unmarshal rejects it
	op := &JsonSchemaOpSpec{
		File:    *makeVal(writeTempSchema(t, `{ "type": "number", "maximum": 1e999 }`)),
		StoreTo: *makeVal("Result"),
	}
	d := dom.ContainerNode()
	err := op.Do(newMockActBuilder().data(d).build())
	assert.ErrorContains(t, err, "cannot unmarshal number 1e999")
	assert.Nil(t, d.Get(pp.MustParse("Result")))
}

func TestJsonSchemaOpDoPipelineSchema(t *testing.T) {
	op := &JsonSchemaOpSpec{
		File:    *makeVal("../../schemas/pipeline.json"),
		StoreTo: *makeVal("Result"),
	}
	d := dom.ContainerNode()
	assert.NoError(t, op.Do(newMockActBuilder().data(d).build()))
	res := d.Get(pp.MustParse("Result")).AsContainer()
	assert.Equal(t, "https://json-schema.org/draft/2020-12/schema", res.Child("$schema").AsLeaf().Value())
	assert.Equal(t, "https://github.com/rkosegi/yaml-pipeline/schemas/pipeline", res.Child("$id").AsLeaf().Value())
	// root "$ref" to "#/$defs/pipelineSpec" is expanded, root's own description wins
	assert.Nil(t, res.Child("$ref"))
	assert.Equal(t, "Pipeline specification", res.Child("description").AsLeaf().Value())
	assert.True(t, res.Child("properties").IsContainer())
	assert.True(t, res.Child("anyOf").IsList())
	assert.Equal(t, "object", res.Child("type").AsLeaf().Value())
	defs := res.Child("$defs").AsContainer()
	assert.True(t, defs.Child("pipelineSpec").IsContainer())
	assert.True(t, defs.Child("actionSpec").IsContainer())
	assert.True(t, defs.Child("jsonSchemaOpSpec").IsContainer())
}

func TestJsonSchemaOpDoPipelineSchemaResolvesRefs(t *testing.T) {
	op := &JsonSchemaOpSpec{
		File:    *makeVal("../../schemas/pipeline.json"),
		StoreTo: *makeVal("Result"),
	}
	d := dom.ContainerNode()
	assert.NoError(t, op.Do(newMockActBuilder().data(d).build()))
	defs := d.Get(pp.MustParse("Result")).AsContainer().Child("$defs").AsContainer()
	props := defs.Child("jsonSchemaOpSpec").AsContainer().Child("properties").AsContainer()

	// description taken from referenced node "#/$defs/storeResultTo"
	storeTo := props.Child("storeTo").AsContainer()
	assert.Nil(t, storeTo.Child("$ref"))
	assert.Equal(t, "string", storeTo.Child("type").AsLeaf().Value())

	// local description takes precedence over one from "#/$defs/osFilePath"
	file := props.Child("file").AsContainer()
	assert.Nil(t, file.Child("$ref"))
	assert.Equal(t, "Path to the file with JSON schema to parse", file.Child("description").AsLeaf().Value())
	assert.Equal(t, "string", file.Child("type").AsLeaf().Value())

	// recursive reference is expanded once, then left as-is
	inner := d.Get(pp.MustParse("Result")).AsContainer().Child("$defs").AsContainer().
		Child("actionSpec").AsContainer().Child("properties").AsContainer().
		Child("steps").AsContainer().Child("additionalProperties").AsContainer()
	assert.Nil(t, inner.Child("$ref"))
	assert.Equal(t, "#/$defs/actionSpec", inner.Child("properties").AsContainer().
		Child("steps").AsContainer().Child("additionalProperties").AsContainer().
		Child("$ref").AsLeaf().Value())
}

func TestResolveLocalRefs(t *testing.T) {
	var doc any
	assert.NoError(t, json.Unmarshal([]byte(`{
  "$defs": {
    "a": { "$ref": "#/$defs/b", "title": "A" },
    "b": { "type": "string", "title": "B", "description": "from B" },
    "self": { "type": "object", "properties": { "next": { "$ref": "#/$defs/self" } } },
    "a~/b": { "type": "integer" },
    "list": [ { "type": "boolean" } ]
  },
  "properties": {
    "chained": { "$ref": "#/$defs/a" },
    "escaped": { "$ref": "#/$defs/a~0~1b" },
    "indexed": { "$ref": "#/$defs/list/0" },
    "root": { "$ref": "#" },
    "missing": { "$ref": "#/$defs/nope" },
    "badIndex": { "$ref": "#/$defs/list/5" },
    "anchor": { "$ref": "#someAnchor" },
    "external": { "$ref": "other.json#/$defs/x" },
    "data": { "const": { "$ref": "#/$defs/b" } }
  }
}`), &doc))
	props := resolveLocalRefs(doc).(map[string]any)["properties"].(map[string]any)
	prop := func(name string) map[string]any { return props[name].(map[string]any) }

	assert.Equal(t, map[string]any{"type": "string", "title": "A", "description": "from B"}, prop("chained"))
	assert.Equal(t, map[string]any{"type": "integer"}, prop("escaped"))
	assert.Equal(t, map[string]any{"type": "boolean"}, prop("indexed"))
	assert.Contains(t, prop("root"), "$defs")
	assert.Equal(t, "#", prop("root")["properties"].(map[string]any)["root"].(map[string]any)["$ref"])
	assert.Equal(t, map[string]any{"$ref": "#/$defs/nope"}, prop("missing"))
	assert.Equal(t, map[string]any{"$ref": "#/$defs/list/5"}, prop("badIndex"))
	assert.Equal(t, map[string]any{"$ref": "#someAnchor"}, prop("anchor"))
	assert.Equal(t, map[string]any{"$ref": "other.json#/$defs/x"}, prop("external"))
	assert.Equal(t, map[string]any{"const": map[string]any{"$ref": "#/$defs/b"}}, prop("data"))
}

func TestLookupJsonPointer(t *testing.T) {
	doc := map[string]any{"a b": []any{"x"}, "s": "str"}
	v, ok := lookupJsonPointer(doc, "/a%20b/0")
	assert.True(t, ok)
	assert.Equal(t, "x", v)
	_, ok = lookupJsonPointer(doc, "/s/0")
	assert.False(t, ok)
	_, ok = lookupJsonPointer(doc, "/a%zz")
	assert.False(t, ok)
	_, ok = lookupJsonPointer(doc, "/a%20b/x")
	assert.False(t, ok)
}

func TestJsonSchemaOpDoSameSchemaTwice(t *testing.T) {
	d := dom.ContainerNode()
	for _, dest := range []string{"First", "Second"} {
		op := &JsonSchemaOpSpec{
			File:    *makeVal("../../schemas/pipeline.json"),
			StoreTo: *makeVal(dest),
		}
		assert.NoError(t, op.Do(newMockActBuilder().data(d).build()))
		assert.NotNil(t, d.Get(pp.MustParse(dest)))
	}
}

func TestJsonSchemaOpString(t *testing.T) {
	op := &JsonSchemaOpSpec{
		File:    *makeVal("schema.json"),
		StoreTo: ValOrRef{Ref: "Config.Dest", isRef: true},
	}
	assert.Equal(t, "JsonSchema[file=[Val=schema.json],storeTo=[Ref=Config.Dest]]", op.String())
}

func TestJsonSchemaOpCloneWith(t *testing.T) {
	d := dom.ContainerNode()
	d.Set(pp.MustParse("Dir"), dom.LeafNode("/schemas"))
	d.Set(pp.MustParse("Dest"), dom.LeafNode("Out"))
	op := &JsonSchemaOpSpec{
		File:    *makeVal("{{ .Dir }}/pipeline.json"),
		StoreTo: ValOrRef{Ref: "{{ .Dest }}.Path", isRef: true},
	}
	clone := op.CloneWith(newMockActBuilder().data(d).build()).(*JsonSchemaOpSpec)
	assert.NotSame(t, op, clone)
	assert.Equal(t, "/schemas/pipeline.json", clone.File.Val)
	assert.Equal(t, "Out.Path", clone.StoreTo.Ref)
	assert.True(t, clone.StoreTo.isRef)
	// original is left untouched
	assert.Equal(t, "{{ .Dir }}/pipeline.json", op.File.Val)
	assert.Equal(t, "{{ .Dest }}.Path", op.StoreTo.Ref)
}

func TestJsonSchemaOpExecuteViaOpSpec(t *testing.T) {
	d := dom.ContainerNode()
	d.Set(pp.MustParse("Dest"), dom.LeafNode("Out"))
	op := &OpSpec{
		JsonSchema: &JsonSchemaOpSpec{
			File:    *makeVal(writeTempSchema(t, testJsonSchema)),
			StoreTo: *makeVal("{{ .Dest }}.Schema"),
		},
	}
	assert.Contains(t, op.String(), "JsonSchema[")
	assert.NoError(t, New(WithData(d)).Execute(op))
	assert.Equal(t, "Person", d.Get(pp.MustParse("Out.Schema.title")).AsLeaf().Value())
}
