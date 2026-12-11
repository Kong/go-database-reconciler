//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/blang/semver/v4"
	deckDump "github.com/kong/go-database-reconciler/pkg/dump"
	"github.com/kong/go-database-reconciler/pkg/utils"
	"github.com/kong/go-kong/kong"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Apply_Custom_Entities(t *testing.T) {
	runWhen(t, "enterprise", ">=3.0.0")
	setup(t)
	client, err := getTestClient()
	if err != nil {
		t.Fatal(err.Error())
	}
	ctx := context.Background()
	tests := []struct {
		name                   string
		initialStateFile       string
		targetPartialStateFile string
	}{
		{
			name:                   "custom entity - degraphql routes",
			initialStateFile:       "testdata/apply/001-custom-entities/initial-state.yaml",
			targetPartialStateFile: "testdata/apply/001-custom-entities/partial-update.yaml",
		},
		{
			name:                   "custom entity - graphql_ratelimiting_cost_decorationss basic",
			initialStateFile:       "testdata/apply/001-custom-entities/initial-state.yaml",
			targetPartialStateFile: "testdata/apply/001-custom-entities/graphql-cost-decoration-basic.yaml",
		},
		{
			name:                   "custom entity - graphql_ratelimiting_cost_decorationss multiple",
			initialStateFile:       "testdata/apply/001-custom-entities/initial-state.yaml",
			targetPartialStateFile: "testdata/apply/001-custom-entities/graphql-cost-decoration-multiple.yaml",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mustResetKongState(ctx, t, client, deckDump.Config{})
			err = sync(tc.initialStateFile)
			require.NoError(t, err)

			err = apply(tc.targetPartialStateFile)
			require.NoError(t, err)
		})
	}
}

func Test_Apply_KeysAndKeySets(t *testing.T) {
	runWhenKongOrKonnect(t, ">=3.1.0")
	setup(t)

	client, err := getTestClient()
	require.NoError(t, err)
	ctx := t.Context()

	tests := []struct {
		name             string
		initialStateFile string
		updateStateFile  string
		expectedState    utils.KongRawState
	}{
		{
			name:             "keys and key_sets",
			initialStateFile: "testdata/apply/002-keys-and-key_sets/initial.yaml",
			updateStateFile:  "testdata/apply/002-keys-and-key_sets/update.yaml",
			expectedState: utils.KongRawState{
				Keys: []*kong.Key{
					{
						ID:   kong.String("f21a7073-1183-4b1c-bd87-4d5b8b18eeb4"),
						Name: kong.String("foo"),
						KID:  kong.String("vsR8NCNV_1_LB06LqudGa2r-T0y4Z6VQVYue9IQz6A4"),
						Set: &kong.KeySet{
							ID: kong.String("d46b0e15-ffbc-4b15-ad92-09ef67935453"),
						},
						JWK: kong.String("{\"kty\": \"RSA\", \"kid\": \"vsR8NCNV_1_LB06LqudGa2r-T0y4Z6VQVYue9IQz6A4\", \"n\": \"v2KAzzfruqctVHaE9WSCWIg1xAhMwxTIK-i56WNqPtpWBo9AqxcVea8NyVctEjUNq_mix5CklNy3ru7ARh7rBG_LU65fzs4fY_uYalul3QZSnr61Gj-cTUB3Gy4PhA63yXCbYRR3gDy6WR_wfis1MS61j0R_AjgXuVufmmC0F7R9qSWfR8ft0CbQgemEHY3ddKeW7T7fKv1jnRwYAkl5B_xtvxRFIYT-uR9NNftixNpUIW7q8qvOH7D9icXOg4_wIVxTRe5QiRYwEFoUbV1V9bFtu5FLal0vZnLaWwg5tA6enhzBpxJNdrS0v1RcPpyeNP-9r3cUDGmeftwz9v95UQ\", \"e\": \"AQAB\", \"alg\": \"A256GCM\"}"), //nolint:lll
					},
					{
						ID:   kong.String("d7cef208-23c3-46f8-94e8-fa1eddf43f0a"),
						Name: kong.String("baz"),
						KID:  kong.String("IiI4ffge7LZXPztrZVOt26zgRt0EPsWPaxAmwhbJhDQ"),
						Set: &kong.KeySet{
							ID: kong.String("d46b0e15-ffbc-4b15-ad92-09ef67935345"),
						},
						JWK: kong.String("{\n      \"kty\": \"RSA\",\n      \"kid\": \"IiI4ffge7LZXPztrZVOt26zgRt0EPsWPaxAmwhbJhDQ\",\n      \"use\": \"sig\",\n      \"alg\": \"RS256\",\n      \"e\": \"AQAB\",\n      \"n\": \"1Sn1X_y-RUzGna0hR00Wu64ZtY5N5BVzpRIby9wQ5EZVyWL9DRhU5PXqM3Y5gzgUVEQu548qQcMKOfs46PhOQudz-HPbwKWzcJCDUeNQsxdAEhW1uJR0EEV_SGJ-jTuKGqoEQc7bNrmhyXBMIeMkTeE_-ys75iiwvNjYphiOhsokC_vRTf_7TOPTe1UQasgxEVSLlTsen0vtK_FXcpbwdxZt02IysICcX5TcWX_XBuFP4cpwI9AS3M-imc01awc1t7FE5UWp62H5Ro2S5V9YwdxSjf4lX87AxYmawaWAjyO595XLuIXA3qt8-irzbCeglR1-cTB7a4I7_AclDmYrpw\"\n  }"), //nolint:lll
					},
					{
						ID:   kong.String("03ad4618-82bb-4375-b9d1-edeefced868d"),
						Name: kong.String("my-pem-key"),
						KID:  kong.String("my-pem-key"),
						Set: &kong.KeySet{
							ID: kong.String("d46b0e15-ffbc-4b15-ad92-09ef67935345"),
						},
						PEM: &kong.PEM{
							PublicKey:  kong.String("-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAqvxMU4LTcHBYmCuLMhMP\nDWlZdcNRXuJkw26MRjLBxXjnPAyDolmuFFMIqPDlSaJkkzu2tn7m9p8KB90wLiMC\nIbDjseruCO+7EaIRY4d6RdpE+XowCjJu7SbC2CqWBAzKkO7WWAunO3KOsQRk1NEK\nI51CoZ26LPYQvjIGIY2/pPxq0Ydl9dyURqVfmTywni1WeScgdEZXuy9WIcobqBST\n8vV5Q5HJsZNFLR7Fy61+HHfnQiWIYyi6h8QRT+Css9y5KbH7KuN6tnb94UZaOmHl\nYeoHcP/CqviZnQOf5804qcVpPKbsGU8jupTriiJZU3a8f59eHV0ybI4ORXYgDSWd\nFQIDAQAB\n-----END PUBLIC KEY-----"),                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               //nolint:lll
							PrivateKey: kong.String("-----BEGIN RSA PRIVATE KEY-----\nMIIEpAIBAAKCAQEAqvxMU4LTcHBYmCuLMhMPDWlZdcNRXuJkw26MRjLBxXjnPAyD\nolmuFFMIqPDlSaJkkzu2tn7m9p8KB90wLiMCIbDjseruCO+7EaIRY4d6RdpE+Xow\nCjJu7SbC2CqWBAzKkO7WWAunO3KOsQRk1NEKI51CoZ26LPYQvjIGIY2/pPxq0Ydl\n9dyURqVfmTywni1WeScgdEZXuy9WIcobqBST8vV5Q5HJsZNFLR7Fy61+HHfnQiWI\nYyi6h8QRT+Css9y5KbH7KuN6tnb94UZaOmHlYeoHcP/CqviZnQOf5804qcVpPKbs\nGU8jupTriiJZU3a8f59eHV0ybI4ORXYgDSWdFQIDAQABAoIBAEOOqAGfATe9y+Nj\n4P2J9jqQU15qK65XuQRWm2npCBKj8IkTULdGw7cYD6XgeFedqCtcPpbgkRUERYxR\n4oV4I5F4OJ7FegNh5QHUjRZMIw2Sbgo8Mtr0jkt5MycBvIAhJbAaDep/wDWGz8Y1\nPDmx1lW3/umoTjURjA/5594+CWiABYzuIi4WprWe4pIKqSKOMHnCYVAD243mwJ7y\nvsatO3LRKYfLw74ifCYhWNBHaZwfw+OO2P5Ku0AGhY4StOLCHobJ8/KkkmkTlYzv\nrcF4cVdvpBfdTEQed0oD7u3xfnp3GpNU3wZFsZJRSVXouhroaMC7en4uMc+5yguW\nqrPIoEkCgYEAxm1UllY9rRfGV6884hdBFKDjE825BC1VlqcRIUEB4CpJvUF/6+A3\ngx5c4nKDJAFQMrWpr4jOcq3iLiWnJ73e80b+JpWFODdt16g2KCOINs1j8vf2U6Og\nx+Vo8vHek/Uomz1n5W0oXrJ4VedHl9NYa8r/YrVXd4k4WcaA0TXmMhMCgYEA3Jit\nzrEmrQIrLK66RgXF2RafA5c3atRHWBb5ddnGk0bV90cfsTsaDMDvpy7ZYgojBNpw\n7U6AYzqnPro6cHEginV97BFb6oetMvOWvljUob+tpnYOofgwk2hw7PeChViX7iS9\nujgTygi8ZIc2G0r7xntH+v6WHKp4yNQiCAyfGTcCgYAYKgZMDJKUOrn3wapraiON\nzI36wmnOnWq33v6SCyWcU+oI9yoJ4pNAD3mGRiW8Q8CtfDv+2W0ywAQ0VHeHunKl\nM7cNodXIY8+nnJ+Dwdf7vIV4eEPyKZIR5dkjBNtzLz7TsOWvJdzts1Q+Od0ZGy7A\naccyER1mvDo1jJvxXlv7KwKBgQDDBK9TdUVt2eb1X5sJ4HyiiN8XO44ggX55IAZ1\n64skFJGARH5+HnPPJpo3wLEpfTCsT7lZ8faKwwWr7NNRKJHOFkS2eDo8QqoZy0NP\nEBUa0evgp6oUAuheyQxcUgwver0GKbEZeg30pHh4nxh0VHv1YnOmL3/h48tYMEHN\nv+q/TQKBgQCXQmN8cY2K7UfZJ6BYEdguQZS5XISFbLNkG8wXQX9vFiF8TuSWawDN\nTrRHVDGwoMGWxjZBLCsitA6zwrMLJZs4RuetKHFou7MiDQ69YGdfNRlRvD5QCJDc\nY0ICsYjI7VM89Qj/41WQyRHYHm7E9key3avMGdbYtxdc0Ku4LnD4zg==\n-----END RSA PRIVATE KEY-----"), //nolint:lll
						},
					},
				},
				KeySets: []*kong.KeySet{
					{
						Name: kong.String("bar"),
						ID:   kong.String("d46b0e15-ffbc-4b15-ad92-09ef67935453"),
					},
					{
						Name: kong.String("bar-new"),
						ID:   kong.String("d46b0e15-ffbc-4b15-ad92-09ef67935345"),
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mustResetKongState(ctx, t, client, deckDump.Config{})
			err := sync(tc.initialStateFile)
			require.NoError(t, err)

			err = apply(tc.updateStateFile)
			require.NoError(t, err)

			testKongState(t, client, false, tc.expectedState, nil)
		})
	}
}

func Test_Apply_NestedEntity(t *testing.T) {
	setup(t)
	client, err := getTestClient()
	require.NoError(t, err)
	ctx := t.Context()

	tests := []struct {
		name             string
		initialStateFile string
		updateStateFile  string
		expectedState    utils.KongRawState
		runWhen          func(t *testing.T)
	}{
		{
			name:             "nested route in service",
			initialStateFile: "testdata/apply/003-nested-entity/route-initial.yaml",
			updateStateFile:  "testdata/apply/003-nested-entity/route-update.yaml",
			expectedState: utils.KongRawState{
				Services: []*kong.Service{
					{
						ConnectTimeout: kong.Int(60000),
						Enabled:        kong.Bool(true),
						Host:           kong.String("httpbin.konghq.com"),
						ID:             kong.String("c34277f2-b3f0-4778-aa6a-7701fc67f65b"),
						Name:           kong.String("test_svc"),
						Path:           kong.String("/anything"),
						Port:           kong.Int(80),
						Protocol:       kong.String("http"),
						ReadTimeout:    kong.Int(60000),
						Retries:        kong.Int(5),
						WriteTimeout:   kong.Int(60000),
						Tags:           nil,
					},
				},
				Routes: []*kong.Route{
					{
						ID:                      kong.String("d533e04a-9136-4439-8522-caed769aa158"),
						Name:                    kong.String("test_rt"),
						Paths:                   []*string{kong.String("/test"), kong.String("/test/abc")},
						PathHandling:            kong.String("v0"),
						PreserveHost:            kong.Bool(false),
						Protocols:               []*string{kong.String("http"), kong.String("https")},
						RegexPriority:           kong.Int(0),
						StripPath:               kong.Bool(true),
						HTTPSRedirectStatusCode: kong.Int(426),
						RequestBuffering:        kong.Bool(true),
						ResponseBuffering:       kong.Bool(true),
						Service: &kong.Service{
							ID: kong.String("c34277f2-b3f0-4778-aa6a-7701fc67f65b"),
						},
					},
				},
			},
		},
		{
			name:             "nested consumer in consumer group",
			initialStateFile: "testdata/apply/003-nested-entity/consumer-group-initial.yaml",
			updateStateFile:  "testdata/apply/003-nested-entity/consumer-group-update.yaml",
			runWhen:          func(t *testing.T) { runWhen(t, "enterprise", ">=2.7.0") },
			expectedState: utils.KongRawState{
				ConsumerGroups: []*kong.ConsumerGroupObject{
					{
						ConsumerGroup: &kong.ConsumerGroup{
							Name: kong.String("gold"),
						},
						Consumers: []*kong.Consumer{
							{
								Username: kong.String("alice"),
								ID:       kong.String("3401bb32-32b2-4d50-8533-6669b27d5a42"),
								Tags:     []*string{kong.String("internal-user"), kong.String("internal-user2")},
							},
						},
					},
				},
				Consumers: []*kong.Consumer{
					{
						Username: kong.String("alice"),
						ID:       kong.String("3401bb32-32b2-4d50-8533-6669b27d5a42"),
						Tags:     []*string{kong.String("internal-user"), kong.String("internal-user2")},
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.runWhen != nil {
				tc.runWhen(t)
			}
			mustResetKongState(ctx, t, client, deckDump.Config{})
			err := sync(tc.initialStateFile)
			require.NoError(t, err)

			err = apply(tc.updateStateFile)
			require.NoError(t, err)

			testKongState(t, client, false, tc.expectedState, nil)
		})
	}
}

func Test_Apply_Service_Route(t *testing.T) {
	setup(t)
	runWhenKongOrKonnect(t, ">=2.8.0")
	client, err := getTestClient()
	require.NoError(t, err)
	ctx := t.Context()

	// Kong >= 3.17 defaults route protocols to https only.
	defaultProtocols := []*string{kong.String("http"), kong.String("https")}
	if getKongVersion(ctx, t, client).GTE(semver.MustParse("3.17.0")) {
		defaultProtocols = []*string{kong.String("https")}
	}

	tests := []struct {
		name             string
		initialStateFile string
		updateStateFile  string
		expectedState    utils.KongRawState
	}{
		{
			name:             "route addition and update for a service",
			initialStateFile: "testdata/apply/005-routes/route-initial.yaml",
			updateStateFile:  "testdata/apply/005-routes/route-update.yaml",
			expectedState: utils.KongRawState{
				Services: []*kong.Service{
					{
						ConnectTimeout: kong.Int(60000),
						Enabled:        kong.Bool(true),
						Host:           kong.String("mockbin.org"),
						ID:             kong.String("c34277f2-b3f0-4778-aa6a-7701fc67f65b"),
						Name:           kong.String("svc1"),
						Port:           kong.Int(80),
						Protocol:       kong.String("http"),
						ReadTimeout:    kong.Int(60000),
						Retries:        kong.Int(5),
						WriteTimeout:   kong.Int(60000),
						Tags:           nil,
					},
				},
				Routes: []*kong.Route{
					{
						ID:                      kong.String("87b6a97e-f3f7-4c47-857a-7464cb9e202b"),
						Name:                    kong.String("r1"),
						Paths:                   []*string{kong.String("/r1")},
						PathHandling:            kong.String("v0"),
						PreserveHost:            kong.Bool(false),
						Protocols:               defaultProtocols,
						RegexPriority:           kong.Int(0),
						StripPath:               kong.Bool(true),
						HTTPSRedirectStatusCode: kong.Int(426),
						RequestBuffering:        kong.Bool(true),
						ResponseBuffering:       kong.Bool(true),
						Service: &kong.Service{
							ID: kong.String("c34277f2-b3f0-4778-aa6a-7701fc67f65b"),
						},
					},
					{
						ID:                      kong.String("87b6a97e-f3f7-4c47-857a-7464cb9e202c"),
						Name:                    kong.String("r2"),
						Paths:                   []*string{kong.String("/r2")},
						PathHandling:            kong.String("v0"),
						PreserveHost:            kong.Bool(false),
						Protocols:               defaultProtocols,
						RegexPriority:           kong.Int(0),
						StripPath:               kong.Bool(true),
						HTTPSRedirectStatusCode: kong.Int(301),
						RequestBuffering:        kong.Bool(true),
						ResponseBuffering:       kong.Bool(true),
						Service: &kong.Service{
							ID: kong.String("c34277f2-b3f0-4778-aa6a-7701fc67f65b"),
						},
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mustResetKongState(ctx, t, client, deckDump.Config{})
			err := sync(tc.initialStateFile)
			require.NoError(t, err)

			err = apply(tc.updateStateFile)
			require.NoError(t, err)

			testKongState(t, client, false, tc.expectedState, nil)
		})
	}
}

func Test_Apply_Consumer_Group_Consumer(t *testing.T) {
	runWhen(t, "enterprise", ">=2.7.0")
	setup(t)
	client, err := getTestClient()
	require.NoError(t, err)
	ctx := t.Context()

	tests := []struct {
		name             string
		initialStateFile string
		updateStateFile  string
		expectedState    utils.KongRawState
		runWhen          func(t *testing.T)
	}{
		{
			name:             "consumer addition and update to consumer group",
			initialStateFile: "testdata/apply/004-consumers-and-groups/consumer-group-consumer-initial.yaml",
			updateStateFile:  "testdata/apply/004-consumers-and-groups/consumer-group-consumer-final.yaml",
			expectedState: utils.KongRawState{
				ConsumerGroups: []*kong.ConsumerGroupObject{
					{
						ConsumerGroup: &kong.ConsumerGroup{
							Name: kong.String("gold"),
						},
						Consumers: []*kong.Consumer{
							{
								Username: kong.String("alice"),
								Tags:     []*string{kong.String("internal-user"), kong.String("internal-user2")},
							},
							{
								Username: kong.String("frank"),
								Tags:     []*string{kong.String("internal-user3")},
							},
						},
					},
				},
				Consumers: []*kong.Consumer{
					{
						Username: kong.String("alice"),
						Tags:     []*string{kong.String("internal-user"), kong.String("internal-user2")},
					},
					{
						Username: kong.String("frank"),
						Tags:     []*string{kong.String("internal-user3")},
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mustResetKongState(ctx, t, client, deckDump.Config{})
			err := sync(tc.initialStateFile)
			require.NoError(t, err)

			err = apply(tc.updateStateFile)
			require.NoError(t, err)

			testKongState(t, client, false, tc.expectedState, nil)
		})
	}
}

func Test_Apply_Consumer_Group_Plugin(t *testing.T) {
	runWhen(t, "enterprise", ">=3.6.0")
	setup(t)
	client, err := getTestClient()
	require.NoError(t, err)
	ctx := t.Context()

	tests := []struct {
		name             string
		initialStateFile string
		updateStateFile  string
		expectedState    utils.KongRawState
		runWhen          func(t *testing.T)
	}{
		{
			name:             "plugin addition to consumer group",
			initialStateFile: "testdata/apply/006-consumer-group-plugins/consumer-group-plugin-initial.yaml",
			updateStateFile:  "testdata/apply/006-consumer-group-plugins/consumer-group-plugin-final.yaml",
			expectedState: utils.KongRawState{
				ConsumerGroups: []*kong.ConsumerGroupObject{
					{
						ConsumerGroup: &kong.ConsumerGroup{
							Name: kong.String("silver"),
						},
					},
				},
				Plugins: []*kong.Plugin{
					{
						Name:         kong.String("ip-restriction"),
						InstanceName: kong.String("default-instance"),
						ConsumerGroup: &kong.ConsumerGroup{
							ID: kong.String("521a90ad-36cb-4e31-a5db-1d979aee40d1"),
						},
						Config: kong.Configuration{
							"allow":   []any{string("10.0.0.0")},
							"deny":    nil,
							"message": nil,
							"status":  nil,
						},
						Enabled:   kong.Bool(true),
						Protocols: kong.StringSlice("grpc", "http", "https", "tcp", "tls", "grpcs"),
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mustResetKongState(ctx, t, client, deckDump.Config{})
			err := sync(tc.initialStateFile)
			require.NoError(t, err)

			err = apply(tc.updateStateFile)
			require.NoError(t, err)

			testKongState(t, client, false, tc.expectedState, nil)
		})
	}
}

func Test_Apply_Plugin_Conditional(t *testing.T) {
	runWhen(t, "enterprise", ">=3.14.0")
	client, err := getTestClient()
	require.NoError(t, err)

	ctx := context.Background()

	// keyAuthConfig is the expected key-auth config; Kong >= 3.17 adds `principals`.
	keyAuthConfig := func() kong.Configuration {
		cfg := kong.Configuration{
			"anonymous":        nil,
			"hide_credentials": bool(true),
			"identity_realms":  []any{map[string]any{"id": nil, "region": nil, "scope": string("cp")}},
			"key_in_body":      bool(false),
			"key_in_header":    bool(true),
			"key_in_query":     bool(true),
			"key_names":        []any{string("apikey")},
			"realm":            nil,
			"run_on_preflight": bool(true),
		}
		if getKongVersion(ctx, t, client).GTE(semver.MustParse("3.17.0")) {
			cfg["principals"] = map[string]any{
				"directory":     string("default"),
				"enabled":       bool(false),
				"error_on_miss": bool(true),
			}
		}
		return cfg
	}
	kongFile := "testdata/sync/003-create-a-plugin/kong-conditional.yaml"

	mustResetKongState(ctx, t, client, deckDump.Config{})
	require.NoError(t, sync(kongFile))

	expectedStatePostSync := utils.KongRawState{
		Plugins: []*kong.Plugin{
			{
				ID:        kong.String("efead952-0a1d-43ec-9794-0ac6abdc7f55"),
				Name:      kong.String("key-auth"),
				Config:    keyAuthConfig(),
				Enabled:   kong.Bool(true),
				Protocols: []*string{kong.String("grpc"), kong.String("grpcs"), kong.String("http"), kong.String("https"), kong.String("ws"), kong.String("wss")},
				Condition: kong.String("route.name != \"health\""),
			},
		},
	}

	testKongState(t, client, false, expectedStatePostSync, nil)

	// apply command to change condition
	updatedFile := "testdata/apply/007-plugin-conditional/updated.yaml"
	require.NoError(t, sync(updatedFile))

	expectedStatePostApply := utils.KongRawState{
		Plugins: []*kong.Plugin{
			{
				ID:        kong.String("efead952-0a1d-43ec-9794-0ac6abdc7f55"),
				Name:      kong.String("key-auth"),
				Config:    keyAuthConfig(),
				Enabled:   kong.Bool(true),
				Protocols: []*string{kong.String("grpc"), kong.String("grpcs"), kong.String("http"), kong.String("https"), kong.String("ws"), kong.String("wss")},
				Condition: kong.String("service.name != \"healthcheck-service\""),
			},
		},
	}

	testKongState(t, client, false, expectedStatePostApply, nil)
}

// test scope:
// - enterprise >=3.15.0
// uncomment post deck update
// func Test_Apply_ClonedPluginDefinitions(t *testing.T) {
// 	runWhen(t, "enterprise", ">=3.15.0")
// 	setup(t)

// 	client, err := getTestClient()
// 	require.NoError(t, err)
// 	ctx := t.Context()

// 	tests := []struct {
// 		name          string
// 		initialFile   string
// 		updateFile    string
// 		expectedState utils.KongRawState
// 		ignoreFields  []cmp.Option
// 	}{
// 		{
// 			name:        "updates cloned plugin definition priority and tags",
// 			initialFile: "testdata/apply/008-cloned-plugin-definitions/initial-cpd-only.yaml",
// 			updateFile:  "testdata/apply/008-cloned-plugin-definitions/update-cpd.yaml",
// 			expectedState: utils.KongRawState{
// 				ClonedPluginDefinitions: []*kong.ClonedPluginDefinition{
// 					{Name: kong.String("new-acl"), Ref: kong.String("acl"), Priority: kong.Uint64(1000), Tags: kong.StringSlice("tag1", "tag2")},
// 					{Name: kong.String("new-file-log"), Ref: kong.String("file-log"), Priority: kong.Uint64(200), Tags: kong.StringSlice("select-me", "tag1", "tag2", "updated-tag")},
// 				},
// 			},
// 		},
// 		{
// 			name:        "updates plugin config linked with cloned definitions",
// 			initialFile: "testdata/apply/008-cloned-plugin-definitions/initial-with-plugins.yaml",
// 			updateFile:  "testdata/apply/008-cloned-plugin-definitions/update-plugin-config.yaml",
// 			expectedState: utils.KongRawState{
// 				ClonedPluginDefinitions: []*kong.ClonedPluginDefinition{
// 					{Name: kong.String("new-acl"), Ref: kong.String("acl"), Priority: kong.Uint64(1000), Tags: kong.StringSlice("tag1", "tag2")},
// 					{Name: kong.String("new-file-log"), Ref: kong.String("file-log"), Priority: kong.Uint64(100), Tags: kong.StringSlice("select-me", "tag1", "tag2")},
// 				},
// 				Plugins: []*kong.Plugin{
// 					{
// 						Name:    kong.String("new-acl"),
// 						Enabled: kong.Bool(true),
// 						Tags:    kong.StringSlice("plugin-tag1"),
// 						Config: kong.Configuration{
// 							"allow":                           []any{"example.com", "example.org"},
// 							"always_use_authenticated_groups": false,
// 							"deny":                            nil,
// 							"hide_groups_header":              true,
// 							"include_consumer_groups":         false,
// 						},
// 					},
// 					{
// 						Name:    kong.String("new-file-log"),
// 						Enabled: kong.Bool(true),
// 						Tags:    kong.StringSlice("plugin-tag1", "plugin-tag2", "select-me"),
// 						Config: kong.Configuration{
// 							"custom_fields_by_lua": nil,
// 							"path":                 "/tmp/file-updated.log",
// 							"reopen":               false,
// 						},
// 					},
// 				},
// 			},
// 			ignoreFields: []cmp.Option{
// 				cmpopts.IgnoreFields(kong.Plugin{}, "Protocols"),
// 			},
// 		},
// 	}

// 	for _, tc := range tests {
// 		t.Run(tc.name, func(t *testing.T) {
// 			mustResetKongState(ctx, t, client, deckDump.Config{
// 				IncludePluginDefinitions: true,
// 			})
// 			require.NoError(t, sync(tc.initialFile, "--include-plugin-definitions"))
// 			require.NoError(t, apply(tc.updateFile, "--include-plugin-definitions"))
// 			testKongState(t, client, false, tc.expectedState, tc.ignoreFields)
// 		})
// 	}
// }

func Test_Apply_AIModels(t *testing.T) {
	setup(t)
	runWhenAIGateway(t, ">=2.0.0")

	client, err := getTestClient()
	require.NoError(t, err)
	ctx := t.Context()

	tests := []struct {
		name          string
		initialFile   string
		updateFile    string
		expectedState utils.KongRawState
	}{
		{
			name:        "updates ai model alias and tags",
			initialFile: "testdata/apply/009-ai-models/initial.yaml",
			updateFile:  "testdata/apply/009-ai-models/update.yaml",
			expectedState: utils.KongRawState{
				AIModels: []*kong.AIModel{
					{
						Name:  kong.String("openai-gpt"),
						Alias: kong.String("gpt-4o-mini"),
						Tags:  kong.StringSlice("tag1", "tag2", "updated-tag"),
					},
				},
			},
		},
		{
			name:        "adds a new ai model without removing existing ones",
			initialFile: "testdata/apply/009-ai-models/initial.yaml",
			updateFile:  "testdata/apply/009-ai-models/add-model.yaml",
			expectedState: utils.KongRawState{
				AIModels: []*kong.AIModel{
					{
						Name:  kong.String("openai-gpt"),
						Alias: kong.String("gpt-4o"),
						Tags:  kong.StringSlice("tag1", "tag2"),
					},
					{
						Name:  kong.String("anthropic-claude"),
						Alias: kong.String("claude-3-5-sonnet"),
						Tags:  kong.StringSlice("tag1", "tag2"),
					},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mustResetKongState(ctx, t, client, deckDump.Config{})
			require.NoError(t, sync(tc.initialFile))
			require.NoError(t, apply(tc.updateFile))
			testKongState(t, client, false, tc.expectedState, nil)
		})
	}
}

func Test_Apply_Plugin_Expressions(t *testing.T) {
	runWhen(t, "enterprise", ">=3.16.0")
	setup(t)
	client, err := getTestClient()
	require.NoError(t, err)

	ctx := context.Background()
	kongFile := "testdata/sync/003-create-a-plugin/kong-expressions.yaml"
	updatedFile := "testdata/apply/010-plugin-expressions/updated.yaml"

	tests := []struct {
		name string
		// expressions expected after the initial sync
		initialExpressions kong.PluginExpressions
		// expressions expected after applying updatedFile
		updatedExpressions kong.PluginExpressions
	}{
		{
			// rate-limiting-advanced drives array fields, one expression per element
			name: "rate-limiting-advanced",
			initialExpressions: kong.PluginExpressions{
				"custom_key": nil,
				"limit":      []any{"5*10"},
			},
			updatedExpressions: kong.PluginExpressions{
				"custom_key": nil,
				"limit":      []any{"7*10"},
			},
		},
		{
			// rate-limiting drives scalar fields, each a single expression
			name: "rate-limiting",
			initialExpressions: kong.PluginExpressions{
				"custom_key": nil,
				"second":     nil,
				"minute":     `consumer.tags.exists(t, t == "vip") ? 1000 : 10`,
				"hour":       nil,
				"day":        `consumer.tags.exists(t, t == "vip") ? 10000 : 1000`,
				"month":      nil,
				"year":       nil,
			},
			updatedExpressions: kong.PluginExpressions{
				"custom_key": nil,
				"second":     nil,
				"minute":     `consumer.tags.exists(t, t == "vip") ? 20 : 5`,
				"hour":       nil,
				"day":        `consumer.tags.exists(t, t == "vip") ? 20000 : 5000`,
				"month":      nil,
				"year":       nil,
			},
		},
	}

	mustResetKongState(ctx, t, client, deckDump.Config{})
	require.NoError(t, sync(kongFile))

	plugins, err := client.Plugins.ListAll(ctx)
	require.NoError(t, err)
	byName := pluginsByName(plugins)
	require.Len(t, byName, 2)

	for _, tc := range tests {
		t.Run(tc.name+" initial", func(t *testing.T) {
			plugin, ok := byName[tc.name]
			require.True(t, ok, "plugin %q not found", tc.name)
			assert.Equal(t, tc.initialExpressions, plugin.Expressions)
		})
	}

	// apply command to change expressions
	require.NoError(t, apply(updatedFile))

	plugins, err = client.Plugins.ListAll(ctx)
	require.NoError(t, err)
	byName = pluginsByName(plugins)

	for _, tc := range tests {
		t.Run(tc.name+" updated", func(t *testing.T) {
			plugin, ok := byName[tc.name]
			require.True(t, ok, "plugin %q not found", tc.name)
			assert.Equal(t, tc.updatedExpressions, plugin.Expressions)
		})
	}
}

func Test_Apply_Features_317x(t *testing.T) {
	runWhen(t, "enterprise", ">=3.17.0")
	setup(t)
	client, err := getTestClient()
	require.NoError(t, err)

	initial := "testdata/sync/052-3.17-features/initial.yaml"
	updated := "testdata/sync/052-3.17-features/updated.yaml"

	// create
	require.NoError(t, apply(initial))
	assertFeature317State(t, client, kong.String("2"), "team", "hmac-sha256", 0)
	// idempotent
	require.NoError(t, apply(initial))
	out, err := diff(initial)
	require.NoError(t, err)
	assert.Equal(t, expectedOutputNoChange, out)

	// update: http_version removed
	require.NoError(t, apply(updated))
	assertFeature317State(t, client, nil, "tier", "hmac-sha512", 5)
	// idempotent
	require.NoError(t, apply(updated))
	out, err = diff(updated)
	require.NoError(t, err)
	assert.Equal(t, expectedOutputNoChange, out)
}

// assertFeature317State asserts the service http_version and the identifying
// config values of the 3.17 plugins in Kong. A zero maxFailures skips that check.
func assertFeature317State(t *testing.T, client *kong.Client, wantHTTPVersion *string, dimName, algorithm string, maxFailures float64) {
	t.Helper()
	ctx := t.Context()

	svc, err := client.Services.Get(ctx, kong.String("svc-http-version"))
	require.NoError(t, err)
	assert.Equal(t, wantHTTPVersion, svc.HTTPVersion)

	plugins, err := client.Plugins.ListAll(ctx)
	require.NoError(t, err)
	byName := pluginsByName(plugins)
	require.Len(t, byName, 3)

	dims, ok := byName["analytics-dimensions"].Config["dimensions"].([]any)
	require.True(t, ok)
	require.Len(t, dims, 1)
	assert.Equal(t, dimName, dims[0].(map[string]any)["name"])

	assert.Equal(t, algorithm, byName["hmac-signature-validator"].Config["algorithm"])

	policy, ok := byName["kong-circuit-breaker"].Config["policy_circuit"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, true, policy["enabled"])
	if maxFailures != 0 {
		assert.Equal(t, maxFailures, policy["max_failures"])
	}
}
