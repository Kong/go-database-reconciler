package file

import (
	"context"
	"fmt"
	"io"

	"github.com/blang/semver/v4"
	"github.com/kong/go-database-reconciler/pkg/dump"
	"github.com/kong/go-database-reconciler/pkg/schema"
	"github.com/kong/go-database-reconciler/pkg/state"
	"github.com/kong/go-database-reconciler/pkg/utils"
	"github.com/kong/go-kong/kong"
	"golang.org/x/sync/errgroup"
)

var (
	// ErrorTransformFalseNotSupported indicates that no transform mode is not supported
	ErrorTransformFalseNotSupported = fmt.Errorf("_transform: false is not supported")
	// ErrorFilenameEmpty indicates that you must provide a filename
	ErrorFilenameEmpty = fmt.Errorf("filename cannot be empty")
)

// RenderConfig contains necessary information to render a correct
// KongConfig from a file.
type RenderConfig struct {
	CurrentState     *state.KongState
	KongVersion      semver.Version
	DiagnosticPolicy utils.DiagnosticPolicy
}

// GetContentFromFiles reads in a file with a slice of filenames and constructs
// a state. If filename is `-`, then it will read from os.Stdin.
// If filename represents a directory, it will traverse the tree
// rooted at filename, read all the files with .yaml, .yml and .json extensions
// and generate a content after a merge of the content from all the files.
//
// If mockEnvVars is true, environment variables are replaced with their names
// instead of their values while rendering templates.
//
// It will return an error if the file representation is invalid
// or if there is any error during processing.
func GetContentFromFiles(filenames []string, mockEnvVars bool) (*Content, error) {
	mode := EnvVarsExpand
	if mockEnvVars {
		mode = EnvVarsMock
	}

	return GetContentFromFilesWithEnvVars(filenames, mode)
}

// GetContentFromFilesWithEnvVars reads state files and allows callers to
// control environment variable handling explicitly.
// EnvVarsExpand expands variables, EnvVarsMock uses variable names as values,
// and EnvVarsSkip skips template rendering entirely.
func GetContentFromFilesWithEnvVars(filenames []string, mode RenderEnvVarsMode) (*Content, error) {
	if len(filenames) == 0 {
		return nil, ErrorFilenameEmpty
	}
	return getContent(filenames, mode)
}

func GetMockContentFromFiles(filenames []string, mode RenderEnvVarsMode) (string, error) {
	if len(filenames) == 0 {
		return "", ErrorFilenameEmpty
	}

	return getMockContent(filenames, mode)
}

// GetContentFromReader reads and validates a single Content from reader, applying
// the same template rendering (per mode) and schema validation as
// GetContentFromFilesWithEnvVars, without requiring a file on disk.
func GetContentFromReader(reader io.Reader, mode RenderEnvVarsMode) (*Content, error) {
	content, err := readContent(reader, mode)
	if err != nil {
		return nil, err
	}
	if err := validateEmptyContent(*content); err != nil {
		return nil, err
	}
	return content, nil
}

// GetForKonnect processes the fileContent and renders a RawState and KonnectRawState
func GetForKonnect(ctx context.Context, fileContent *Content,
	opt RenderConfig, client *kong.Client,
) (*utils.KongRawState, *utils.KonnectRawState, error) {
	var builder stateBuilder
	// setup
	builder.targetContent = fileContent
	builder.currentState = opt.CurrentState
	builder.kongVersion = opt.KongVersion
	builder.client = client
	builder.ctx = ctx
	builder.disableDynamicDefaults = true
	builder.includeLicenses = false
	builder.diagnosticPolicy = opt.DiagnosticPolicy

	if fileContent.Transform != nil && !*fileContent.Transform {
		return nil, nil, ErrorTransformFalseNotSupported
	}

	kongState, konnectState, err := builder.build()
	if err != nil {
		return nil, nil, fmt.Errorf("building state: %w", err)
	}
	return kongState, konnectState, nil
}

// Get process the fileContent and renders a RawState.
// IDs of entities are matches based on currentState.
func Get(ctx context.Context, fileContent *Content, opt RenderConfig, dumpConfig dump.Config, wsClient *kong.Client) (
	*utils.KongRawState, error,
) {
	var builder stateBuilder
	// setup
	builder.targetContent = fileContent
	builder.currentState = opt.CurrentState
	builder.kongVersion = opt.KongVersion
	builder.client = wsClient
	builder.ctx = ctx
	builder.skipCACerts = dumpConfig.SkipCACerts
	builder.isKonnect = dumpConfig.KonnectControlPlane != ""
	builder.includeLicenses = dumpConfig.IncludeLicenses
	builder.isPartialApply = dumpConfig.IsPartialApply
	builder.isConsumerGroupPolicyOverrideSet = dumpConfig.IsConsumerGroupPolicyOverrideSet
	builder.skipHashForBasicAuth = dumpConfig.SkipHashForBasicAuth
	builder.skipReferenceValidation = dumpConfig.SkipReferenceValidation
	builder.skipDefaults = dumpConfig.SkipDefaults
	builder.schemaRegistry = dumpConfig.SchemaRegistry
	builder.diagnosticPolicy = dumpConfig.DiagnosticPolicy

	if len(dumpConfig.SelectorTags) > 0 {
		builder.selectTags = dumpConfig.SelectorTags
	}

	if len(dumpConfig.LookUpSelectorTagsConsumers) > 0 {
		builder.lookupTagsConsumers = dumpConfig.LookUpSelectorTagsConsumers
	}

	if len(dumpConfig.LookUpSelectorTagsRoutes) > 0 {
		builder.lookupTagsRoutes = dumpConfig.LookUpSelectorTagsRoutes
	}

	if len(dumpConfig.LookUpSelectorTagsServices) > 0 {
		builder.lookupTagsServices = dumpConfig.LookUpSelectorTagsServices
	}

	if len(dumpConfig.LookUpSelectorTagsConsumerGroups) > 0 {
		builder.lookupTagsConsumerGroups = dumpConfig.LookUpSelectorTagsConsumerGroups
	}

	if len(dumpConfig.LookUpSelectorTagsPartials) > 0 {
		builder.lookupTagsPartials = dumpConfig.LookUpSelectorTagsPartials
	}

	if fileContent.Transform != nil && !*fileContent.Transform {
		return nil, ErrorTransformFalseNotSupported
	}

	state, _, err := builder.build()
	if err != nil {
		return nil, fmt.Errorf("building state: %w", err)
	}

	if builder.skipDefaults {
		if builder.schemaRegistry == nil {
			builder.schemaRegistry = schema.NewRegistry(builder.client, builder.isKonnect)
		}

		group, newCtx := errgroup.WithContext(ctx)
		dump.RemoveDefaultsFromState(newCtx, group, state, builder.schemaRegistry)
		err := group.Wait()
		if err != nil {
			return nil, err
		}
	}

	return state, nil
}

func ensureJSON(m map[string]any) map[string]any {
	res := map[string]any{}
	for k, v := range m {
		switch v2 := v.(type) {
		case map[any]any:
			res[fmt.Sprint(k)] = yamlToJSON(v2)
		case []any:
			var array []any
			for _, element := range v2 {
				switch el := element.(type) {
				case map[any]any:
					array = append(array, yamlToJSON(el))
				default:
					array = append(array, el)
				}
			}
			if array != nil {
				res[fmt.Sprint(k)] = array
			} else {
				res[fmt.Sprint(k)] = v
			}
		default:
			res[fmt.Sprint(k)] = v
		}
	}
	return res
}

func yamlToJSON(m map[any]any) map[string]any {
	res := map[string]any{}
	for k, v := range m {
		switch v2 := v.(type) {
		case map[any]any:
			res[fmt.Sprint(k)] = yamlToJSON(v2)
		default:
			res[fmt.Sprint(k)] = v
		}
	}
	return res
}
