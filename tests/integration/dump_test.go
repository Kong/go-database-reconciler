//go:build integration

package integration

import (
	"context"
	"path/filepath"
	"testing"

	deckDump "github.com/kong/go-database-reconciler/pkg/dump"
	"github.com/kong/go-database-reconciler/pkg/file"
	"github.com/kong/go-kong/kong"
	"github.com/kong/go-kong/kong/custom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

func Test_Dump_SelectTags_30(t *testing.T) {
	tests := []struct {
		name         string
		stateFile    string
		expectedFile string
	}{
		{
			name:         "dump with select-tags",
			stateFile:    "testdata/dump/001-entities-with-tags/kong.yaml",
			expectedFile: "testdata/dump/001-entities-with-tags/expected30.yaml",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runWhen(t, "kong", ">=3.0.0 <3.1.0")
			setup(t)

			require.NoError(t, sync(tc.stateFile))

			output, err := dump(
				"--select-tag", "managed-by-deck",
				"--select-tag", "org-unit-42",
				"-o", "-",
			)
			require.NoError(t, err)

			expected, err := readFile(tc.expectedFile)
			require.NoError(t, err)
			assert.Equal(t, output, expected)
		})
	}
}

func Test_Dump_SelectTags_3x(t *testing.T) {
	tests := []struct {
		name         string
		stateFile    string
		expectedFile string
	}{
		{
			name:         "dump with select-tags",
			stateFile:    "testdata/dump/001-entities-with-tags/kong.yaml",
			expectedFile: "testdata/dump/001-entities-with-tags/expected.yaml",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runWhen(t, "kong", ">=3.1.0 <3.8.0")
			setup(t)

			require.NoError(t, sync(tc.stateFile))

			output, err := dump(
				"--select-tag", "managed-by-deck",
				"--select-tag", "org-unit-42",
				"-o", "-",
			)
			require.NoError(t, err)

			expected, err := readFile(tc.expectedFile)
			require.NoError(t, err)
			assert.Equal(t, output, expected)
		})
	}
}

func Test_Dump_SelectTags_Post_38x(t *testing.T) {
	tests := []struct {
		name           string
		stateFile      string
		expectedFile   string
		runWhenVersion string
	}{
		{
			name:           "dump with select-tags >=3.8.0 <3.10.0",
			stateFile:      "testdata/dump/001-entities-with-tags/kong.yaml",
			expectedFile:   "testdata/dump/001-entities-with-tags/expected38.yaml",
			runWhenVersion: ">=3.8.0 <3.10.0",
		},
		{
			name:           "dump with select-tags >=3.10.0 < 3.11.0",
			stateFile:      "testdata/dump/001-entities-with-tags/kong.yaml",
			expectedFile:   "testdata/dump/001-entities-with-tags/expected310.yaml",
			runWhenVersion: ">=3.10.0 <3.11.0",
		},
		{
			name:           "dump with select-tags >=3.11.0",
			stateFile:      "testdata/dump/001-entities-with-tags/kong.yaml",
			expectedFile:   "testdata/dump/001-entities-with-tags/expected311.yaml",
			runWhenVersion: ">=3.11.0 <3.12.0",
		},
		{
			name:           "dump with select-tags >=3.12.0",
			stateFile:      "testdata/dump/001-entities-with-tags/kong.yaml",
			expectedFile:   "testdata/dump/001-entities-with-tags/expected312.yaml",
			runWhenVersion: ">=3.12.0 <3.17.0",
		},
		{
			// Kong 3.17 adds config_risk_metrics to the prometheus plugin.
			name:           "dump with select-tags >=3.17.0",
			stateFile:      "testdata/dump/001-entities-with-tags/kong.yaml",
			expectedFile:   "testdata/dump/001-entities-with-tags/expected317.yaml",
			runWhenVersion: ">=3.17.0",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runWhen(t, "kong", tc.runWhenVersion)
			setup(t)

			require.NoError(t, sync(tc.stateFile))

			output, err := dump(
				"--select-tag", "managed-by-deck",
				"--select-tag", "org-unit-42",
				"-o", "-",
			)
			require.NoError(t, err)

			expected, err := readFile(tc.expectedFile)
			require.NoError(t, err)
			assert.Equal(t, output, expected)
		})
	}
}

func Test_Dump_SkipConsumers(t *testing.T) {
	tests := []struct {
		name          string
		stateFile     string
		expectedFile  string
		skipConsumers bool
		runWhen       func(t *testing.T)
	}{
		{
			name:          "3.2 & 3.3 dump with skip-consumers",
			stateFile:     "testdata/dump/002-skip-consumers/kong.yaml",
			expectedFile:  "testdata/dump/002-skip-consumers/expected.yaml",
			skipConsumers: true,
			runWhen:       func(t *testing.T) { runWhen(t, "enterprise", ">=3.2.0 <3.4.0") },
		},
		{
			name:          "3.2 & 3.3 dump with no skip-consumers",
			stateFile:     "testdata/dump/002-skip-consumers/kong.yaml",
			expectedFile:  "testdata/dump/002-skip-consumers/expected-no-skip.yaml",
			skipConsumers: false,
			runWhen:       func(t *testing.T) { runWhen(t, "enterprise", ">=3.2.0 <3.4.0") },
		},
		{
			name:          "3.4 dump with skip-consumers",
			stateFile:     "testdata/dump/002-skip-consumers/kong34.yaml",
			expectedFile:  "testdata/dump/002-skip-consumers/expected.yaml",
			skipConsumers: true,
			runWhen:       func(t *testing.T) { runWhen(t, "enterprise", ">=3.4.0 <3.5.0") },
		},
		{
			name:          "3.4 dump with no skip-consumers",
			stateFile:     "testdata/dump/002-skip-consumers/kong34.yaml",
			expectedFile:  "testdata/dump/002-skip-consumers/expected-no-skip-34.yaml",
			skipConsumers: false,
			runWhen:       func(t *testing.T) { runWhen(t, "enterprise", ">=3.4.0 <3.5.0") },
		},
		{
			name:          "3.5 dump with skip-consumers",
			stateFile:     "testdata/dump/002-skip-consumers/kong34.yaml",
			expectedFile:  "testdata/dump/002-skip-consumers/expected.yaml",
			skipConsumers: true,
			runWhen:       func(t *testing.T) { runWhen(t, "enterprise", ">=3.5.0") },
		},
		{
			name:          "3.5 dump with no skip-consumers",
			stateFile:     "testdata/dump/002-skip-consumers/kong34.yaml",
			expectedFile:  "testdata/dump/002-skip-consumers/expected-no-skip-35.yaml",
			skipConsumers: false,
			runWhen:       func(t *testing.T) { runWhen(t, "enterprise", ">=3.5.0 <3.8.0") },
		},
		{
			name:          "3.8.1 dump with no skip-consumers",
			stateFile:     "testdata/dump/002-skip-consumers/kong34.yaml",
			expectedFile:  "testdata/dump/002-skip-consumers/expected-no-skip-38.yaml",
			skipConsumers: false,
			runWhen:       func(t *testing.T) { runWhen(t, "enterprise", ">=3.8.0 <3.9.0") },
		},
		{
			name:          "3.9.0 dump with no skip-consumers",
			stateFile:     "testdata/dump/002-skip-consumers/kong34.yaml",
			expectedFile:  "testdata/dump/002-skip-consumers/expected-no-skip-39.yaml",
			skipConsumers: false,
			runWhen:       func(t *testing.T) { runWhen(t, "enterprise", ">=3.9.0 <3.10.0") },
		},
		{
			name:          "3.10.0 dump with no skip-consumers",
			stateFile:     "testdata/dump/002-skip-consumers/kong34.yaml",
			expectedFile:  "testdata/dump/002-skip-consumers/expected-no-skip-310.yaml",
			skipConsumers: false,
			runWhen:       func(t *testing.T) { runWhen(t, "enterprise", ">=3.10.0 <3.12.0") },
		},
		{
			name:          "3.12.0 dump with no skip-consumers",
			stateFile:     "testdata/dump/002-skip-consumers/kong34.yaml",
			expectedFile:  "testdata/dump/002-skip-consumers/expected-no-skip-312.yaml",
			skipConsumers: false,
			runWhen:       func(t *testing.T) { runWhen(t, "enterprise", ">=3.12.0 <3.17.0") },
		},
		{
			name:          "3.17.0 dump with no skip-consumers",
			stateFile:     "testdata/dump/002-skip-consumers/kong34.yaml",
			expectedFile:  "testdata/dump/002-skip-consumers/expected-no-skip-317.yaml",
			skipConsumers: false,
			runWhen:       func(t *testing.T) { runWhen(t, "enterprise", ">=3.17.0") },
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.runWhen(t)
			setup(t)

			require.NoError(t, sync(tc.stateFile))

			var (
				output string
				err    error
			)
			if tc.skipConsumers {
				output, err = dump(
					"--skip-consumers",
					"-o", "-",
				)
			} else {
				output, err = dump(
					"-o", "-",
				)
			}
			require.NoError(t, err)

			expected, err := readFile(tc.expectedFile)
			require.NoError(t, err)
			assert.Equal(t, expected, output)
		})
	}
}

func Test_Dump_SkipConsumers_Konnect(t *testing.T) {
	tests := []struct {
		name          string
		stateFile     string
		expectedFile  string
		skipConsumers bool
	}{
		{
			name:          "dump with skip-consumers",
			stateFile:     "testdata/dump/002-skip-consumers/kong34.yaml",
			expectedFile:  "testdata/dump/002-skip-consumers/expected_konnect.yaml",
			skipConsumers: true,
		},
		{
			name:          "dump with no skip-consumers",
			stateFile:     "testdata/dump/002-skip-consumers/kong34.yaml",
			expectedFile:  "testdata/dump/002-skip-consumers/expected-no-skip_konnect.yaml",
			skipConsumers: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runWhenKonnect(t)
			setup(t)

			require.NoError(t, sync(tc.stateFile))

			var (
				output string
				err    error
			)
			if tc.skipConsumers {
				output, err = dump(
					"--skip-consumers",
					"-o", "-",
				)
			} else {
				output, err = dump(
					"-o", "-",
				)
			}
			require.NoError(t, err)

			expected, err := readFile(tc.expectedFile)
			require.NoError(t, err)
			assert.Equal(t, expected, output)
		})
	}
}

func Test_Dump_KonnectRename(t *testing.T) {
	tests := []struct {
		name         string
		stateFile    string
		expectedFile string
		flags        []string
	}{
		{
			name:         "dump with konnect-control-plane-name",
			stateFile:    "testdata/sync/026-konnect-rename/konnect_test_cp.yaml",
			expectedFile: "testdata/sync/026-konnect-rename/konnect_test_cp.yaml",
			flags:        []string{"--konnect-control-plane-name", "test"},
		},
		{
			name:         "dump with konnect-runtime-group-name",
			stateFile:    "testdata/sync/026-konnect-rename/konnect_test_rg.yaml",
			expectedFile: "testdata/sync/026-konnect-rename/konnect_test_cp.yaml",
			flags:        []string{"--konnect-runtime-group-name", "test"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(func() {
				reset(t, tc.flags...)
			})
			runWhenKonnect(t)
			setup(t)

			require.NoError(t, sync(tc.stateFile))

			var (
				output string
				err    error
			)
			flags := []string{"-o", "-", "--with-id"}
			flags = append(flags, tc.flags...)
			output, err = dump(flags...)

			require.NoError(t, err)

			expected, err := readFile(tc.expectedFile)
			require.NoError(t, err)
			assert.Equal(t, expected, output)
		})
	}
}

func Test_Dump_ConsumerGroupConsumersWithCustomID(t *testing.T) {
	runWhen(t, "enterprise", ">=3.0.0")
	setup(t)

	require.NoError(t, sync("testdata/sync/028-consumer-group-consumers-custom_id/kong.yaml"))

	var output string
	flags := []string{"-o", "-", "--with-id"}
	output, err := dump(flags...)
	require.NoError(t, err)

	expected, err := readFile("testdata/sync/028-consumer-group-consumers-custom_id/kong.yaml")
	require.NoError(t, err)
	assert.Equal(t, expected, output)
}

func Test_Dump_ConsumerGroupConsumersWithCustomID_Konnect(t *testing.T) {
	runWhen(t, "konnect", "")
	setup(t)

	require.NoError(t, sync("testdata/sync/028-consumer-group-consumers-custom_id/kong.yaml"))

	var output string
	flags := []string{"-o", "-", "--with-id"}
	output, err := dump(flags...)
	require.NoError(t, err)

	expected, err := readFile("testdata/dump/003-consumer-group-consumers-custom_id/konnect.yaml")
	require.NoError(t, err)
	assert.Equal(t, expected, output)
}

func Test_Dump_CustomEntities(t *testing.T) {
	kong.RunWhenEnterprise(t, ">=3.0.0", kong.RequiredFeatures{})
	setup(t)

	require.NoError(t, sync("testdata/sync/001-create-a-service/kong3x.yaml"))
	// Create a degraphql_route attached to the service after created a service by dedicated client
	// because deck sync does not support custom entities.
	const serviceID = "58076db2-28b6-423b-ba39-a797193017f7" // ID of the service in the config file
	client, err := getTestClient()
	require.NoError(t, err)
	r, err := client.DegraphqlRoutes.Create(context.Background(), &kong.DegraphqlRoute{
		Service: &kong.Service{
			ID: kong.String(serviceID),
		},
		URI:   kong.String("/graphql"),
		Query: kong.String("query{ name }"),
	})
	require.NoError(t, err, "Should create degraphql_routes sucessfully")
	t.Logf("Created degraphql_routes %s attached to service %s", *r.ID, serviceID)

	// Since degraphql_route does not run cascade delete on services, we need to clean it up after the test.
	t.Cleanup(func() {
		err := client.DegraphqlRoutes.Delete(context.Background(), kong.String(serviceID), r.ID)
		require.NoError(t, err, "should delete degraphql_routes in cleanup")
	})

	// Call dump.Get with custom entities because deck's `dump` command does not support custom entities.
	rawState, err := deckDump.Get(context.Background(), client, deckDump.Config{
		CustomEntityTypes: []string{"degraphql_routes"},
	})
	require.NoError(t, err, "Should dump from Kong successfully")
	require.Len(t, rawState.CustomEntities, 1, "Dumped raw state should contain 1 custom entity")
	// check entity type
	typ := rawState.CustomEntities[0].Type()
	require.Equal(t, custom.Type("degraphql_routes"), typ, "Entity should have type degraphql_routes")
	// check fields of the entity
	obj := rawState.CustomEntities[0].Object()
	uri, ok := obj["uri"].(string)
	require.Truef(t, ok, "'uri' field should have type 'string' but actual '%T'", obj["uri"])
	require.Equal(t, "/graphql", uri)
	query, ok := obj["query"].(string)
	require.Truef(t, ok, "'query' field should have type 'string' but actual '%T'", obj["query"])
	require.Equal(t, "query{ name }", query)
}

func Test_Dump_KeysAndKeySets(t *testing.T) {
	runWhen(t, "kong", ">=3.1.0")
	setup(t)

	tests := []struct {
		name         string
		stateFile    string
		expectedFile string
	}{
		{
			name:         "dump keys and key-sets - jwk keys",
			stateFile:    "testdata/dump/005-keys-and-key_sets/kong.yaml",
			expectedFile: "testdata/dump/005-keys-and-key_sets/kong.yaml",
		},
		{
			name:         "dump keys and key-sets - pem keys",
			stateFile:    "testdata/dump/005-keys-and-key_sets/kong-pem.yaml",
			expectedFile: "testdata/dump/005-keys-and-key_sets/kong-pem.yaml",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, sync(tc.stateFile))

			output, err := dump("-o", "-", "--with-id")
			require.NoError(t, err)

			expected, err := readFile(tc.expectedFile)
			require.NoError(t, err)
			assert.Equal(t, expected, output)
		})
	}
}

func Test_Dump_PluginWithPartials_Select_Tags(t *testing.T) {
	runWhen(t, "kong", ">=3.10.0")
	setup(t)

	tests := []struct {
		name            string
		stateFile       string
		expectedFile    string
		expectedWarning string
		runWhenVersion  string
	}{
		{
			name:         "dump with select-tags: global plugins with partials",
			stateFile:    "testdata/dump/006-plugin-partials/plugin-partials-different-tags-global.yaml",
			expectedFile: "testdata/dump/006-plugin-partials/select-tagged-dump-global.yaml",
			expectedWarning: "Warning: partial my-redis-config referenced in plugin rate-limiting not found in state.\n" +
				"Ensure valid `default_lookup_tags` are set before syncing.\n",
			runWhenVersion: ">=3.10.0 <3.17.0",
		},
		{
			name:         "dump with select-tags: global plugins with partials",
			stateFile:    "testdata/dump/006-plugin-partials/plugin-partials-different-tags-global.yaml",
			expectedFile: "testdata/dump/006-plugin-partials/select-tagged-dump-global-317.yaml",
			expectedWarning: "Warning: partial my-redis-config referenced in plugin rate-limiting not found in state.\n" +
				"Ensure valid `default_lookup_tags` are set before syncing.\n",
			runWhenVersion: ">=3.17.0",
		},
		{
			name:         "dump with select-tags: nested plugins with partials",
			stateFile:    "testdata/dump/006-plugin-partials/plugin-partials-different-tags-nested.yaml",
			expectedFile: "testdata/dump/006-plugin-partials/select-tagged-dump-nested.yaml",
			expectedWarning: "Warning: partial redis-svc referenced in plugin rate-limiting not found in state.\n" +
				"Ensure valid `default_lookup_tags` are set before syncing.\n",
			runWhenVersion: ">=3.10.0 <3.17.0",
		},
		{
			name:         "dump with select-tags: nested plugins with partials",
			stateFile:    "testdata/dump/006-plugin-partials/plugin-partials-different-tags-nested.yaml",
			expectedFile: "testdata/dump/006-plugin-partials/select-tagged-dump-nested-317.yaml",
			expectedWarning: "Warning: partial redis-svc referenced in plugin rate-limiting not found in state.\n" +
				"Ensure valid `default_lookup_tags` are set before syncing.\n",
			runWhenVersion: ">=3.17.0",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runWhen(t, "kong", tc.runWhenVersion)
			require.NoError(t, sync(tc.stateFile))

			flags := []string{"-o", "-", "--select-tag", "example"}
			stdout, stderr, err := dumpWithStdErrCheck(flags...)
			require.NoError(t, err)

			expected, err := readFile(tc.expectedFile)
			require.NoError(t, err)
			assert.Equal(t, expected, stdout)
			assert.Equal(t, tc.expectedWarning, stderr)
		})
	}
}

func Test_Dump_Services_TLS_Sans(t *testing.T) {
	runWhen(t, "enterprise", ">=3.10.0")

	tests := []struct {
		name         string
		stateFile    string
		expectedFile string
	}{
		{
			name:         "dump services with TLS SANs",
			stateFile:    "testdata/sync/046-service-tls-sans/kong.yaml",
			expectedFile: "testdata/dump/007-services-tls-sans/kong.yaml",
		},
		{
			name:         "dump services with https but no TLS SANs",
			stateFile:    "testdata/sync/046-service-tls-sans/no-tls-https.yaml",
			expectedFile: "testdata/dump/007-services-tls-sans/no-tls-https.yaml",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			setup(t)
			require.NoError(t, sync(tc.stateFile))

			output, err := dump("-o", "-", "--with-id")
			require.NoError(t, err)

			expected, err := readFile(tc.expectedFile)
			require.NoError(t, err)
			assert.Equal(t, expected, output)
		})
	}
}

func Test_Dump_Plugin_Conditional(t *testing.T) {
	tests := []struct {
		name           string
		expectedFile   string
		runWhenVersion string
	}{
		{
			name:           "dump plugin with condition",
			expectedFile:   "testdata/dump/008-plugin-conditional/expected.yaml",
			runWhenVersion: ">=3.14.0 <3.15.0",
		},
		{
			// Kong 3.17 adds principals and principals_cache to the key-auth config.
			name:           "dump plugin with condition",
			expectedFile:   "testdata/dump/008-plugin-conditional/expected-317.yaml",
			runWhenVersion: ">=3.17.0",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runWhen(t, "enterprise", tc.runWhenVersion)
			setup(t)
			client, err := getTestClient()
			require.NoError(t, err)

			ctx := context.Background()
			kongFile := "testdata/sync/003-create-a-plugin/kong-conditional.yaml"

			mustResetKongState(ctx, t, client, deckDump.Config{})
			require.NoError(t, sync(kongFile))

			// resync with no error
			output, err := dump("-o", "-", "--with-id")
			require.NoError(t, err)

			expected, err := readFile(tc.expectedFile)
			require.NoError(t, err)
			assert.Equal(t, expected, output)
		})
	}
}

// test scope:
// - enterprise >=3.15.0
// uncomment post deck update
// func Test_Dump_ClonedPluginDefinitions(t *testing.T) {
// 	runWhen(t, "enterprise", ">=3.15.0")
// 	setup(t)

// 	client, err := getTestClient()
// 	require.NoError(t, err)
// 	ctx := t.Context()

// 	tests := []struct {
// 		name         string
// 		dumpFlags    []string
// 		expectedFile string
// 	}{
// 		{
// 			name:         "dump includes all cloned plugin definitions",
// 			dumpFlags:    []string{"-o", "-", "--include-plugin-definitions"},
// 			expectedFile: "testdata/dump/009-cloned-plugin-definitions/expected.yaml",
// 		},
// 		{
// 			name:         "select tags filter cloned plugin definitions",
// 			dumpFlags:    []string{"--select-tag", "select-me", "-o", "-", "--include-plugin-definitions"},
// 			expectedFile: "testdata/dump/009-cloned-plugin-definitions/expected-select-me.yaml",
// 		},
// 	}

// 	mustResetKongState(ctx, t, client, deckDump.Config{
// 		IncludePluginDefinitions: true,
// 	})
// 	require.NoError(t, sync("testdata/sync/049-cloned-plugin-definitions/kong.yaml", "--include-plugin-definitions"))

// 	for _, tc := range tests {
// 		t.Run(tc.name, func(t *testing.T) {
// 			output, err := dump(tc.dumpFlags...)
// 			require.NoError(t, err)

// 			expected, err := readFile(tc.expectedFile)
// 			require.NoError(t, err)
// 			assert.Equal(t, expected, output)
// 		})
// 	}
// }

// func Test_Dump_AIModels(t *testing.T) {
// 	setup(t)
// 	runWhenAIGateway(t, ">=2.0.0")

// 	client, err := getTestClient()
// 	require.NoError(t, err)
// 	ctx := t.Context()

// 	tests := []struct {
// 		name         string
// 		dumpFlags    []string
// 		expectedFile string
// 	}{
// 		{
// 			name:         "dump includes all ai models",
// 			dumpFlags:    []string{"-o", "-"},
// 			expectedFile: "testdata/dump/010-ai-models/expected.yaml",
// 		},
// 		{
// 			name:         "select tags filter ai models",
// 			dumpFlags:    []string{"--select-tag", "select-me", "-o", "-"},
// 			expectedFile: "testdata/dump/010-ai-models/expected-select-me.yaml",
// 		},
// 	}

// 	mustResetKongState(ctx, t, client, deckDump.Config{})
// 	require.NoError(t, sync("testdata/sync/050-ai-models/kong.yaml"))

// 	for _, tc := range tests {
// 		t.Run(tc.name, func(t *testing.T) {
// 			output, err := dump(tc.dumpFlags...)
// 			require.NoError(t, err)

// 			expected, err := readFile(tc.expectedFile)
// 			require.NoError(t, err)
// 			assert.Equal(t, expected, output)
// 		})
// 	}
// }

func Test_Dump_Plugin_Expressions(t *testing.T) {
	runWhen(t, "enterprise", ">=3.16.0")
	client, err := getTestClient()
	require.NoError(t, err)

	ctx := context.Background()
	kongFile := "testdata/sync/003-create-a-plugin/kong-expressions.yaml"

	mustResetKongState(ctx, t, client, deckDump.Config{})
	require.NoError(t, sync(kongFile))

	dumpFile := filepath.Join(t.TempDir(), "dump.yaml")
	_, err = dump("-o", dumpFile, "--with-id", "--yes")
	require.NoError(t, err)

	output, err := readFile(dumpFile)
	require.NoError(t, err)

	// the dumped file round-trips the plugins and their expressions
	var dumped struct {
		Plugins []file.FPlugin `json:"plugins"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(output), &dumped))
	byName := make(map[string]file.FPlugin, len(dumped.Plugins))
	for _, plugin := range dumped.Plugins {
		byName[*plugin.Name] = plugin
	}
	require.Len(t, byName, 2)

	tests := []struct {
		name string
		// expressions the dumped file is expected to round-trip, including the
		// unset scalar fields Kong fills with null
		expressions kong.PluginExpressions
	}{
		{
			// rate-limiting-advanced drives array fields, one expression per element
			name: "rate-limiting-advanced",
			expressions: kong.PluginExpressions{
				"custom_key": nil,
				"limit":      []any{"5*10"},
			},
		},
		{
			// rate-limiting drives scalar fields, each a single expression
			name: "rate-limiting",
			expressions: kong.PluginExpressions{
				"custom_key": nil,
				"second":     nil,
				"minute":     `consumer.tags.exists(t, t == "vip") ? 1000 : 10`,
				"hour":       nil,
				"day":        `consumer.tags.exists(t, t == "vip") ? 10000 : 1000`,
				"month":      nil,
				"year":       nil,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plugin, ok := byName[tc.name]
			require.True(t, ok, "plugin %q not found", tc.name)
			assert.Equal(t, tc.expressions, plugin.Expressions)
		})
	}

	// the dumped file matches Kong's state, so diffing it shows no changes
	out, err := diff(dumpFile)
	require.NoError(t, err)
	assert.Equal(t, expectedOutputNoChange, out)

	// and so does the original file
	out, err = diff(kongFile)
	require.NoError(t, err)
	assert.Equal(t, expectedOutputNoChange, out)
}

func Test_Dump_HTTPVersion_And_NewPlugins_317x(t *testing.T) {
	runWhen(t, "enterprise", ">=3.17.0")
	setup(t)

	stateFile := "testdata/sync/052-3.17-features/initial.yaml"
	require.NoError(t, sync(stateFile))

	output, err := dump("-o", "-", "--with-id")
	require.NoError(t, err)

	expected, err := readFile("testdata/dump/011-3.17-features/expected.yaml")
	require.NoError(t, err)
	assert.Equal(t, expected, output)

	// the dumped state round-trips: diffing the original file shows no changes
	out, err := diff(stateFile)
	require.NoError(t, err)
	assert.Equal(t, expectedOutputNoChange, out)
}
