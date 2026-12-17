package bundle

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/tektoncd/pipeline/pkg/client/clientset/versioned/scheme"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/runtime/serializer"
	"k8s.io/apimachinery/pkg/util/yaml"
	sigsyaml "sigs.k8s.io/yaml"
)

// decodedElementHandler is a function type that processes a single decoded resource from #decodeObjects. Errors are
// returned as is. Each invocation is given the GVR of the element, the parsed struct, and the raw JSON bytes.
type decodedElementHandler func(gvr *schema.GroupVersionKind, element runtime.Object, raw []byte) error

func decodeObjects(contents string, handler decodedElementHandler) error {
	return decodeObjectsWithOptions(contents, decodeOptions{}, handler)
}

// decodeOptions changes how decodeObjectsWithOptions treats the input.
type decodeOptions struct {
	// strict rejects unknown and duplicate fields instead of dropping them.
	strict bool
	// keepGoing collects the errors of objects that fail to decode and moves
	// on to the next document instead of stopping at the first one.
	keepGoing bool
}

func decodeObjectsWithOptions(contents string, opts decodeOptions, handler decodedElementHandler) error {
	yamlDecoder := yaml.NewYAMLOrJSONDecoder(strings.NewReader(contents), 4096)
	var mutators []serializer.CodecFactoryOptionsMutator
	if opts.strict {
		mutators = append(mutators, serializer.EnableStrict)
	}
	tektonDecoder := serializer.NewCodecFactory(scheme.Scheme, mutators...).UniversalDeserializer()

	var duplicateKeys map[int]error
	if opts.strict {
		duplicateKeys = duplicateKeyErrors(contents)
	}

	var errs []error

	// Scratch object to decode raw manifest into.
	spec := runtime.RawExtension{}
	for doc := 1; ; doc++ {
		// Note that the code below mostly mirrors
		// https://github.com/kubernetes/cli-runtime/blob/b4586cbefd3668543b8b2b56845419e39ad1792f/pkg/resource/visitor.go#L572
		if err := yamlDecoder.Decode(&spec); err != nil {
			if err == io.EOF {
				break
			}
			// The rest of the stream can't be read, but keep what was already
			// collected so earlier failures aren't hidden.
			return errors.Join(append(errs, fmt.Errorf("found a spec that isn't YAML or JSON parseable (document %d): %w", doc, err))...)
		}

		spec.Raw = bytes.TrimSpace(spec.Raw)
		if len(spec.Raw) == 0 || bytes.Equal(spec.Raw, []byte("null")) {
			continue
		}

		specInJSON := string(spec.Raw)
		obj, gvr, err := tektonDecoder.Decode(spec.Raw, nil, nil)
		if dupErr := duplicateKeys[doc]; dupErr != nil {
			err = fmt.Errorf("failed to parse string as a Tekton object (document %d): %w", doc, dupErr)
		} else if err != nil {
			err = fmt.Errorf("failed to parse string as a Tekton object (document %d): %w: %q", doc, sanitizeDecodeError(err), truncate(specInJSON))
		} else if gvr == nil {
			err = fmt.Errorf("failed to parse raw tekton object with no kind or apiVersion (document %d): %s", doc, truncate(specInJSON))
		}
		if err != nil {
			if !opts.keepGoing {
				return err
			}
			errs = append(errs, err)
			continue
		}

		if err = handler(gvr, obj, spec.Raw); err != nil {
			return err
		}
	}
	return errors.Join(errs...)
}

// duplicateKeyErrors returns, by document number, the YAML documents in contents
// that repeat a key. Converting YAML to JSON keeps only the last value of a
// repeated key, so the strict decoder never sees the duplicate. JSON streams are
// skipped since their raw bytes reach the strict decoder unchanged.
func duplicateKeyErrors(contents string) map[int]error {
	if _, _, isJSON := yaml.GuessJSONStream(strings.NewReader(contents), 4096); isJSON {
		return nil
	}
	reader := yaml.NewYAMLReader(bufio.NewReader(strings.NewReader(contents)))
	errs := map[int]error{}
	for doc := 1; ; doc++ {
		raw, err := reader.Read()
		if err != nil {
			return errs
		}
		if _, err := sigsyaml.YAMLToJSONStrict(raw); err != nil {
			errs[doc] = err
		}
	}
}

// sanitizeDecodeError replaces decoder errors that embed the whole manifest, like the
// missing kind and apiVersion ones, so the snippet limit is not bypassed.
func sanitizeDecodeError(err error) error {
	switch {
	case runtime.IsMissingKind(err):
		return errors.New("object 'kind' is missing")
	case runtime.IsMissingVersion(err):
		return errors.New("object 'apiVersion' is missing")
	}
	return err
}

// maxErrorSnippet keeps error messages readable when a whole object is quoted
const maxErrorSnippet = 200

func truncate(s string) string {
	if len(s) <= maxErrorSnippet {
		return s
	}
	return s[:maxErrorSnippet] + "..."
}
