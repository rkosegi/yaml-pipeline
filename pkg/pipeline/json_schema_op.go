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
	"fmt"
	"maps"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/kaptinlin/jsonschema"
	"github.com/rkosegi/yaml-toolkit/dom"
)

func (j *JsonSchemaOpSpec) String() string {
	return fmt.Sprintf("JsonSchema[file=%s,storeTo=%s]", j.File.String(), j.StoreTo.String())
}

func (j *JsonSchemaOpSpec) CloneWith(ctx ActionContext) Action {
	return &JsonSchemaOpSpec{
		File:    *j.File.CloneWith(ctx),
		StoreTo: *j.StoreTo.CloneWith(ctx),
	}
}

func (j *JsonSchemaOpSpec) Do(ctx ActionContext) error {
	fname := j.File.Resolve(ctx)
	ctx.Logger().Log("loading schema from file", fname)
	data, err := os.ReadFile(fname)
	if err != nil {
		return err
	}
	// compile to validate the schema, but store its (normalized) JSON form,
	// because compiled schema contains cyclic references for recursive schemas.
	// Fresh compiler is used every time, as it refuses to compile schema with same "$id" twice.
	if _, err = jsonschema.NewCompiler().Compile(data); err != nil {
		return err
	}
	var raw any
	if err = json.Unmarshal(data, &raw); err != nil {
		return err
	}
	p := j.StoreTo.Resolve(ctx)
	ctx.Logger().Log("setting schema to DOM at", p)
	ctx.Data().Set(pp.MustParse(p), dom.DecodeAnyToNode(resolveLocalRefs(raw)))
	ctx.InvalidateSnapshot()
	return nil
}

// keywords whose values are instance data rather than subschemas, "$ref" within them must not be resolved.
var jsonSchemaDataKeywords = map[string]bool{
	"const":    true,
	"default":  true,
	"enum":     true,
	"examples": true,
}

// resolveLocalRefs returns copy of JSON schema document where every local "$ref" ("#..." JSON pointer into the same
// document) is replaced by content of referenced node. Keywords placed next to "$ref" take precedence over those
// from referenced node, e.g. local "description" overrides referenced one.
// Recursive references can't be expanded indefinitely, so reference that points to node which is already being
// expanded is left untouched, as are references that point outside of document or can't be resolved.
func resolveLocalRefs(root any) any {
	r := &refResolver{root: root, active: map[string]bool{}}
	return r.resolve(root)
}

type refResolver struct {
	root any
	// set of references that are currently being expanded, used to detect cycles
	active map[string]bool
}

func (r *refResolver) resolve(n any) any {
	switch v := n.(type) {
	case map[string]any:
		if ref, ok := v["$ref"].(string); ok && strings.HasPrefix(ref, "#") && !r.active[ref] {
			if target, found := lookupJsonPointer(r.root, ref[1:]); found {
				r.active[ref] = true
				resolved, isObj := r.resolve(target).(map[string]any)
				delete(r.active, ref)
				if isObj {
					out := maps.Clone(resolved)
					for k, val := range v {
						if k != "$ref" {
							out[k] = r.resolveChild(k, val)
						}
					}
					return out
				}
			}
		}
		out := make(map[string]any, len(v))
		for k, val := range v {
			out[k] = r.resolveChild(k, val)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, val := range v {
			out[i] = r.resolve(val)
		}
		return out
	default:
		return n
	}
}

func (r *refResolver) resolveChild(key string, val any) any {
	if jsonSchemaDataKeywords[key] {
		return val
	}
	return r.resolve(val)
}

// lookupJsonPointer resolves URI fragment encoded JSON pointer (RFC 6901) against given document.
func lookupJsonPointer(doc any, ptr string) (any, bool) {
	ptr, err := url.PathUnescape(ptr)
	if err != nil {
		return nil, false
	}
	if ptr == "" {
		return doc, true
	}
	if !strings.HasPrefix(ptr, "/") {
		// plain-name fragment (anchor) is not supported
		return nil, false
	}
	curr := doc
	for tok := range strings.SplitSeq(ptr[1:], "/") {
		tok = strings.ReplaceAll(strings.ReplaceAll(tok, "~1", "/"), "~0", "~")
		switch c := curr.(type) {
		case map[string]any:
			next, ok := c[tok]
			if !ok {
				return nil, false
			}
			curr = next
		case []any:
			idx, err := strconv.Atoi(tok)
			if err != nil || idx < 0 || idx >= len(c) {
				return nil, false
			}
			curr = c[idx]
		default:
			return nil, false
		}
	}
	return curr, true
}
