// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

// This file contains data structures and helper functions for recording
// and replaying acceptance test interactions via go-vcr.
//
// The central data structures are two maps - one for storing VCR-enabled
// provider meta, and another for storing "randomness" sources used to
// generate resource names deterministically. The key for both maps is
// a test name, representing a single acceptance test. Reads and writes
// to both structures are always wrapped in a lock to a global mutex.
// Where possible the lock is acquired and released immediately after
// referencing the data (rather than deferring the Unlock) to reduce
// the amount of time parallelized tests spend waiting to access a
// shared data structure.
//
// Additionally this file contains wrapped variants of core testing
// features from terraform-plugin-testing such as Test/ParallelTest
// structures and randomized ID generation helpers. In all cases
// these should be preferred over the bare plugin testing variants
// to ensure VCR recording and replaying function as expected.

package acctest

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/xml"
	"fmt"
	"io"
	"math/rand" //nolint:gosec // Deterministic PRNG required for VCR test reproducibility
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	cleanhttp "github.com/hashicorp/go-cleanhttp"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	sdkacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-provider-aws/internal/conns"
	"github.com/hashicorp/terraform-provider-aws/internal/errs/sdkdiag"
	tfjson "github.com/hashicorp/terraform-provider-aws/internal/json"
	"github.com/hashicorp/terraform-provider-aws/internal/provider"
	"github.com/hashicorp/terraform-provider-aws/internal/vcr"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/cassette"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/recorder"
)

// providerMetaStore caches the provider instance and AWS client for a
// running test.
//
// The provider pointer is stored to distinguish repeated configuration
// calls within a single test step (where the cached meta is returned
// as-is) from configuration of a new provider instance in a subsequent
// step (where the provider must be re-configured, e.g. to pick up
// changed default_tags). When a new provider instance is detected, the
// VCR-enabled HTTP client from the prior entry is carried forward to
// ensure all interactions for the test are recorded to a single cassette.
type providerMetaStore struct {
	provider *schema.Provider
	meta     *conns.AWSClient
}

type metaMap map[string]*providerMetaStore

func (m metaMap) Lock() {
	conns.GlobalMutexKV.Lock(m.key())
}

func (m metaMap) Unlock() {
	conns.GlobalMutexKV.Unlock(m.key())
}

func (m metaMap) key() string {
	return "vcr-metas"
}

type randomnessSource struct {
	seed   int64
	source rand.Source
}

type randomnessSourceMap map[string]*randomnessSource

func (m randomnessSourceMap) Lock() {
	conns.GlobalMutexKV.Lock(m.key())
}

func (m randomnessSourceMap) Unlock() {
	conns.GlobalMutexKV.Unlock(m.key())
}

func (m randomnessSourceMap) key() string {
	return "vcr-randomness-sources"
}

var (
	providerMetas     = metaMap(make(map[string]*providerMetaStore, 0))
	randomnessSources = randomnessSourceMap(make(map[string]*randomnessSource, 0))
)

// ProviderMeta returns the current provider's state (AKA "meta" or "conns.AWSClient")
func ProviderMeta(_ context.Context, t *testing.T) *conns.AWSClient {
	t.Helper()

	providerMetas.Lock()
	store, ok := providerMetas[t.Name()]
	providerMetas.Unlock()

	var meta *conns.AWSClient
	if !ok {
		meta = Provider.Meta().(*conns.AWSClient)
	} else {
		meta = store.meta
	}

	return meta
}

// vcrEnabledProtoV5ProviderFactories returns ProtoV5ProviderFactories ready for use
// with VCR
func vcrEnabledProtoV5ProviderFactories(ctx context.Context, t *testing.T, input map[string]func() (tfprotov5.ProviderServer, error)) map[string]func() (tfprotov5.ProviderServer, error) {
	t.Helper()

	output := make(map[string]func() (tfprotov5.ProviderServer, error), len(input))

	for name := range input {
		output[name] = func() (tfprotov5.ProviderServer, error) {
			providerServerFactory, primary, err := provider.ProtoV5ProviderServerFactory(ctx)

			if err != nil {
				return nil, err
			}

			primary.ConfigureContextFunc = vcrProviderConfigureContextFunc(primary, primary.ConfigureContextFunc, t)

			return providerServerFactory(), nil
		}
	}

	return output
}

// vcrProviderConfigureContextFunc returns a provider configuration function returning
// cached provider instance state
//
// This is necessary as ConfigureContextFunc is called multiple times for a given test,
// each time creating a new HTTP client. VCR requires a single HTTP client to handle all
// interactions.
func vcrProviderConfigureContextFunc(provider *schema.Provider, configureContextFunc schema.ConfigureContextFunc, t *testing.T) schema.ConfigureContextFunc {
	return func(ctx context.Context, d *schema.ResourceData) (any, diag.Diagnostics) {
		var diags diag.Diagnostics
		testName := t.Name()

		providerMetas.Lock()
		store, ok := providerMetas[testName]
		providerMetas.Unlock()

		// Return cached meta if the same provider instance is being reconfigured
		// (e.g. during plan, apply, refresh within a single test step).
		if ok && store.provider == provider {
			return store.meta, nil
		}

		// Reuse the existing VCR-enabled HTTP client if one was already created
		// for a prior step, otherwise create a new one with a recorder.
		var httpClient *http.Client
		var err error
		if ok {
			httpClient = store.meta.HTTPClient(ctx)
		} else {
			httpClient, err = vcrHTTPClient(ctx, testName)
			if err != nil {
				return nil, sdkdiag.AppendFromErr(diags, err)
			}
		}

		// Use the wrapped HTTP Client for AWS APIs.
		// As the HTTP client is used in the provider's ConfigureContextFunc
		// we must do this setup before calling the ConfigureContextFunc.
		var meta *conns.AWSClient
		if v, ok := provider.Meta().(*conns.AWSClient); ok {
			meta = v
		} else {
			meta = new(conns.AWSClient)
		}
		meta.SetHTTPClient(ctx, httpClient)
		provider.SetMeta(meta)

		if v, ds := configureContextFunc(ctx, d); ds.HasError() {
			return nil, append(diags, ds...)
		} else {
			meta = v.(*conns.AWSClient)
		}

		s, err := vcrRandomnessSource(t)
		if err != nil {
			return nil, sdkdiag.AppendFromErr(diags, err)
		}
		meta.SetRandomnessSource(s.source)

		providerMetas.Lock()
		providerMetas[testName] = &providerMetaStore{provider: provider, meta: meta}
		providerMetas.Unlock()

		return meta, diags
	}
}

// vcrSensitiveHeaderHook is an after capture hook to remove sensitive HTTP headers.
func vcrSensitiveHeaderHook(i *cassette.Interaction) error {
	delete(i.Request.Headers, "Authorization")
	delete(i.Request.Headers, "X-Amz-Security-Token")
	return nil
}

// vcrMatcherFunc defines how VCR will match requests to stored interactions.
func vcrMatcherFunc(ctx context.Context) recorder.MatcherFunc {
	return func(r *http.Request, i cassette.Request) bool {
		if r.Method != i.Method {
			return false
		}

		if r.URL.String() != i.URL {
			return false
		}

		if r.Body == nil {
			return true
		}

		var b bytes.Buffer
		if _, err := b.ReadFrom(r.Body); err != nil {
			tflog.Debug(ctx, "Failed to read request body from cassette", map[string]any{
				"error": err,
			})
			return false
		}

		r.Body = io.NopCloser(&b)
		body := b.String()
		// If body matches identically, we are done.
		if body == i.Body {
			return true
		}

		// https://awslabs.github.io/smithy/1.0/spec/aws/index.html#aws-protocols.
		switch contentType := r.Header.Get("Content-Type"); contentType {
		case "application/json", "application/x-amz-json-1.0", "application/x-amz-json-1.1":
			// JSON might be the same, but reordered. Try parsing and comparing.
			return tfjson.EqualStrings(body, i.Body)

		case "application/xml":
			// XML might be the same, but reordered. Try parsing and comparing.
			var requestXML, cassetteXML any

			if err := xml.Unmarshal([]byte(body), &requestXML); err != nil {
				tflog.Debug(ctx, "Failed to unmarshal request XML", map[string]any{
					"error": err,
				})
				return false
			}

			if err := xml.Unmarshal([]byte(i.Body), &cassetteXML); err != nil {
				tflog.Debug(ctx, "Failed to unmarshal cassette XML", map[string]any{
					"error": err,
				})
				return false
			}

			return reflect.DeepEqual(requestXML, cassetteXML)
		}

		return false
	}
}

func vcrHTTPClient(ctx context.Context, testName string) (*http.Client, error) {
	vcrMode, err := vcr.Mode()
	if err != nil {
		return nil, err
	}

	// Real transport config, cribbed from aws-sdk-go-base.
	httpClient := cleanhttp.DefaultPooledClient()
	transport := httpClient.Transport.(*http.Transport)
	transport.MaxIdleConnsPerHost = 10
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{
			MinVersion: tls.VersionTLS13,
		}
	}

	cassetteName := filepath.Join(vcr.Path(), vcrFileName(testName))

	// Create a VCR recorder around a default HTTP client.
	r, err := recorder.New(cassetteName,
		recorder.WithHook(vcrSensitiveHeaderHook, recorder.AfterCaptureHook),
		recorder.WithMatcher(vcrMatcherFunc(ctx)),
		recorder.WithMode(vcrMode),
		recorder.WithRealTransport(httpClient.Transport),
		recorder.WithSkipRequestLatency(true),
	)
	if err != nil {
		return httpClient, err
	}

	httpClient.Transport = r
	return httpClient, nil
}

// vcrRandomnessSource returns a rand.Source for VCR testing
//
// In RECORD_ONLY mode, generates a new seed to use as a source. This seed is
// saved to a file when the recorder is closed.
// In REPLAY_ONLY mode, reads a seed from a file and creates a source from it.
func vcrRandomnessSource(t *testing.T) (*randomnessSource, error) {
	t.Helper()
	testName := t.Name()

	randomnessSources.Lock()
	s, ok := randomnessSources[testName]
	randomnessSources.Unlock()

	if ok {
		return s, nil
	}

	vcrMode, err := vcr.Mode()
	if err != nil {
		return nil, err
	}

	switch vcrMode {
	case recorder.ModeRecordOnly:
		seed := rand.Int63() //nolint:gosec // Deterministic PRNG required for VCR test reproducibility
		s = &randomnessSource{
			seed:   seed,
			source: rand.NewSource(seed),
		}
	case recorder.ModeReplayOnly:
		seed, err := readSeedFromFile(vcrSeedFile(vcr.Path(), testName))

		if err != nil {
			return nil, fmt.Errorf("no cassette found on disk for %s, please replay this testcase in RECORD_ONLY mode - %w", testName, err)
		}

		s = &randomnessSource{
			seed:   seed,
			source: rand.NewSource(seed),
		}
	default:
		t.Log("unsupported VCR mode")
		t.FailNow()
	}

	randomnessSources.Lock()
	randomnessSources[testName] = s
	randomnessSources.Unlock()

	return s, nil
}

// closeVCRRecorder closes the VCR recorder, saving the cassette and randomness seed
func closeVCRRecorder(ctx context.Context, t *testing.T) {
	t.Helper()
	testName := t.Name()

	// Don't close the recorder if we're running because of a panic.
	if p := recover(); p != nil {
		panic(p)
	}

	providerMetas.Lock()
	store, ok := providerMetas[testName]
	providerMetas.Unlock()

	if ok {
		if !t.Failed() {
			if v, ok := store.meta.HTTPClient(ctx).Transport.(*recorder.Recorder); ok {
				if err := v.Stop(); err != nil {
					t.Error(err)
				}
			}
		}

		providerMetas.Lock()
		delete(providerMetas, testName)
		providerMetas.Unlock()
	} else {
		t.Log("provider meta not found for test", testName)
	}

	// Save the randomness seed.
	randomnessSources.Lock()
	s, ok := randomnessSources[testName]
	randomnessSources.Unlock()

	if ok {
		if !t.Failed() {
			if err := writeSeedToFile(s.seed, vcrSeedFile(vcr.Path(), t.Name())); err != nil {
				t.Error(err)
			}
		}

		randomnessSources.Lock()
		delete(randomnessSources, testName)
		randomnessSources.Unlock()
	} else {
		t.Log("randomness source not found for test", testName)
	}
}

// vcrConfigureWrapper returns a [ConfigureWrapper] that records or replays
// AWS API HTTP traffic for t. It returns nil when [vcr.IsEnabled] is false,
// which [chainConfigureWrappers] silently skips, so the wrapper is a true
// no-op outside VCR mode.
//
// The provider is captured here for the within-step cache check that
// [vcrProviderConfigureContextFunc] performs; it must be the same
// [*schema.Provider] whose ConfigureContextFunc the wrapper is composed
// onto, which is why this helper is built per factory invocation.
func vcrConfigureWrapper(provider *schema.Provider, t *testing.T) ConfigureWrapper {
	if !vcr.IsEnabled() {
		return nil
	}
	return func(next schema.ConfigureContextFunc) schema.ConfigureContextFunc {
		return vcrProviderConfigureContextFunc(provider, next, t)
	}
}

// vcrAutoWrapDisabledTests holds the set of *testing.T values for which
// VCR's auto-wrap path in [vcrTestCase] should be skipped because the
// caller has already composed VCR into the test's factories via
// [ProtoV5ProviderFactoriesWithWrappers]. Cleared on test cleanup.
var vcrAutoWrapDisabledTests sync.Map // map[*testing.T]struct{}

// disableVCRAutoWrap signals to [vcrTestCase] that t's factories already
// include VCR wrapping, so the auto-wrap path should not double-wrap.
// Idempotent; the cleanup is registered exactly once per t.
func disableVCRAutoWrap(t *testing.T) {
	if _, loaded := vcrAutoWrapDisabledTests.LoadOrStore(t, struct{}{}); !loaded {
		t.Cleanup(func() { vcrAutoWrapDisabledTests.Delete(t) })
	}
}

// isVCRAutoWrapDisabled reports whether [disableVCRAutoWrap] has been
// called for t.
func isVCRAutoWrapDisabled(t *testing.T) bool {
	_, ok := vcrAutoWrapDisabledTests.Load(t)
	return ok
}

// vcrTestCase configures VCR for the given TestCase, wrapping any
// ProtoV5ProviderFactories at the test case or step level
//
// Returns false if no factories were found or if ExternalProviders are
// configured (which VCR cannot record) and the test should be skipped.
func vcrTestCase(ctx context.Context, t *testing.T, c *resource.TestCase) bool {
	t.Helper()

	if c.ExternalProviders != nil {
		return false
	}

	// If the caller built factories via ProtoV5ProviderFactoriesWithWrappers,
	// VCR was composed transparently at construction time and the auto-wrap
	// path here would double-wrap.
	if isVCRAutoWrapDisabled(t) {
		return c.ProtoV5ProviderFactories != nil || stepFactoriesPresent(c)
	}

	if c.ProtoV5ProviderFactories != nil {
		c.ProtoV5ProviderFactories = vcrEnabledProtoV5ProviderFactories(ctx, t, c.ProtoV5ProviderFactories)
		return true
	}

	var hasFactories bool
	for i := range c.Steps {
		if c.Steps[i].ExternalProviders != nil {
			return false
		}
		if c.Steps[i].ProtoV5ProviderFactories != nil {
			hasFactories = true
			c.Steps[i].ProtoV5ProviderFactories = vcrEnabledProtoV5ProviderFactories(ctx, t, c.Steps[i].ProtoV5ProviderFactories)
		}
	}
	return hasFactories
}

// stepFactoriesPresent reports whether any step in c declares its own
// ProtoV5ProviderFactories.
func stepFactoriesPresent(c *resource.TestCase) bool {
	for i := range c.Steps {
		if c.Steps[i].ProtoV5ProviderFactories != nil {
			return true
		}
	}
	return false
}

// ParallelTest wraps resource.ParallelTest, initializing VCR if enabled
func ParallelTest(ctx context.Context, t *testing.T, c resource.TestCase) {
	t.Helper()

	if vcr.IsEnabled() {
		if !vcrTestCase(ctx, t, &c) {
			t.Skip("ProtoV5ProviderFactories not set at TestCase or TestStep level")
		}
		defer closeVCRRecorder(ctx, t)
	}

	resource.ParallelTest(t, c)
}

// Test wraps resource.Test, initializing VCR if enabled
func Test(ctx context.Context, t *testing.T, c resource.TestCase) {
	t.Helper()

	if vcr.IsEnabled() {
		if !vcrTestCase(ctx, t, &c) {
			t.Skip("ProtoV5ProviderFactories not set at TestCase or TestStep level")
		}
		defer closeVCRRecorder(ctx, t)
	}

	resource.Test(t, c)
}

// RandInt is a VCR-friendly replacement for sdkacctest.RandInt
func RandInt(t *testing.T) int {
	t.Helper()

	if !vcr.IsEnabled() {
		return sdkacctest.RandInt()
	}

	s, err := vcrRandomnessSource(t)
	if err != nil {
		t.Fatal(err)
	}

	return rand.New(s.source).Int() //nolint:gosec // Deterministic PRNG required for VCR test reproducibility
}

// RandomWithPrefix is a VCR-friendly replacement for sdkacctest.RandomWithPrefix
func RandomWithPrefix(t *testing.T, prefix string) string {
	t.Helper()

	return fmt.Sprintf("%s-%d", prefix, RandInt(t))
}

// RandIntRange is a VCR-friendly replacement for sdkacctest.RandIntRange
func RandIntRange(t *testing.T, minInt int, maxInt int) int {
	t.Helper()

	if !vcr.IsEnabled() {
		return sdkacctest.RandIntRange(minInt, maxInt)
	}

	s, err := vcrRandomnessSource(t)
	if err != nil {
		t.Fatal(err)
	}

	return rand.New(s.source).Intn(maxInt-minInt) + minInt //nolint:gosec // Deterministic PRNG required for VCR test reproducibility
}

const (
	// CharSetAlphaNum is the alphanumeric character set for use with
	// RandStringFromCharSet
	CharSetAlphaNum = "abcdefghijklmnopqrstuvwxyz012346789"

	// CharSetAlpha is the alphabetical character set for use with
	// RandStringFromCharSet
	CharSetAlpha = "abcdefghijklmnopqrstuvwxyz"
)

// RandString is a VCR-friendly replacement for sdkacctest.RandString
func RandString(t *testing.T, strlen int) string {
	t.Helper()

	return RandStringFromCharSet(t, strlen, CharSetAlphaNum)
}

// RandStringFromCharSet is a VCR-friendly replacement for sdkacctest.RandStringFromCharSet
func RandStringFromCharSet(t *testing.T, strlen int, charSet string) string {
	t.Helper()

	result := make([]byte, strlen)
	for i := range strlen {
		result[i] = charSet[RandIntRange(t, 0, len(charSet))]
	}
	return string(result)
}

func vcrFileName(name string) string {
	return strings.ReplaceAll(name, "/", "_")
}

func vcrSeedFile(path, name string) string {
	return filepath.Join(path, fmt.Sprintf("%s.seed", vcrFileName(name)))
}

func readSeedFromFile(fileName string) (int64, error) {
	// Max number of digits for int64 is 19.
	data := make([]byte, 19)
	f, err := os.Open(fileName)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	_, err = f.Read(data)
	if err != nil {
		return 0, err
	}

	// Remove NULL characters from seed.
	return strconv.ParseInt(string(bytes.Trim(data, "\x00")), 10, 64)
}

func writeSeedToFile(seed int64, fileName string) error {
	return os.WriteFile(fileName, []byte(strconv.FormatInt(seed, 10)), 0644) //nolint:mnd
}
