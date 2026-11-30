package plugins

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerifierAndRuntime(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	dir := writePackage(t, privateKey, minimalSourceWASM(false))
	verifier := Verifier{Trust: TrustStore{"test-key": publicKey}, HostVersion: Version{Major: 0, Minor: 1}, ABI: "alcor-json-v1", Catalog: NewCatalog()}

	pkg, err := verifier.LoadDirectory(dir)
	require.NoError(t, err)
	loaded, err := (Runtime{}).Load(context.Background(), pkg)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, loaded.Close(context.Background())) })

	output, err := loaded.Invoke(context.Background(), "fetch", []byte(`{"limit":10}`))
	require.NoError(t, err)
	assert.Empty(t, output)
}

func TestVerifierRejectsTamperingAndUntrustedPublisher(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	dir := writePackage(t, privateKey, minimalSourceWASM(false))
	verifier := Verifier{Trust: TrustStore{"test-key": publicKey}, HostVersion: Version{Major: 0, Minor: 1}, ABI: "alcor-json-v1", Catalog: NewCatalog()}

	require.NoError(t, os.WriteFile(filepath.Join(dir, wasmFilename), []byte("tampered"), 0o600))
	_, err = verifier.LoadDirectory(dir)
	assert.ErrorContains(t, err, "checksum mismatch")

	dir = writePackage(t, privateKey, minimalSourceWASM(false))
	verifier.Trust = TrustStore{}
	_, err = verifier.LoadDirectory(dir)
	assert.ErrorContains(t, err, "not trusted")
}

func TestCatalogRejectsReservedCapability(t *testing.T) {
	manifest := testManifest()
	manifest.Capabilities = []Capability{{Type: "processor/v1", Entrypoints: map[string]string{"process": "process"}}}
	err := NewCatalog().Validate(manifest)
	assert.ErrorContains(t, err, "reserved but not executable")
}

func TestRuntimeRejectsImportsAndHonorsTimeout(t *testing.T) {
	manifest := testManifest()
	withImport := VerifiedPackage{Manifest: manifest, WASM: importedFunctionWASM()}
	_, err := (Runtime{}).Load(context.Background(), withImport)
	assert.ErrorContains(t, err, "imports are denied")

	manifest.Permissions.Budget.Timeout = 10 * time.Millisecond
	manifest.Permissions.Budget.TimeoutText = "10ms"
	loaded, err := (Runtime{}).Load(context.Background(), VerifiedPackage{Manifest: manifest, WASM: minimalSourceWASM(true)})
	require.NoError(t, err)
	t.Cleanup(func() { _ = loaded.Close(context.Background()) })
	_, err = loaded.Invoke(context.Background(), "fetch", nil)
	assert.Error(t, err)
}

func TestManifestCompatibilityAndLimits(t *testing.T) {
	assert.True(t, HostCompatible(Version{Major: 0, Minor: 1, Patch: 2}, ">=0.1.0 <0.2.0"))
	assert.False(t, HostCompatible(Version{Major: 0, Minor: 2}, ">=0.1.0 <0.2.0"))
	manifest := testManifest()
	manifest.Permissions.Budget.MemoryMiB = 0
	assert.ErrorContains(t, manifest.Validate(), "memory_mib")
}

func writePackage(t *testing.T, privateKey ed25519.PrivateKey, wasm []byte) string {
	return writePackageManifest(t, privateKey, wasm, testManifest())
}

func writePackageManifest(t *testing.T, privateKey ed25519.PrivateKey, wasm []byte, manifest Manifest) string {
	t.Helper()
	dir := t.TempDir()
	manifestRaw, err := json.Marshal(manifest)
	require.NoError(t, err)
	wasmDigest := sha256.Sum256(wasm)
	digest := packageDigest(manifestRaw, wasmDigest)
	files := map[string][]byte{
		manifestFilename:  manifestRaw,
		wasmFilename:      wasm,
		checksumFilename:  []byte(hex.EncodeToString(wasmDigest[:])),
		signatureFilename: []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(privateKey, digest[:]))),
	}
	for name, data := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), data, 0o600))
	}
	return dir
}

func testManifest() Manifest {
	return Manifest{
		ManifestVersion: 1, ID: "org.alcor.fixture", Name: "Fixture", Version: "1.0.0",
		Host: ">=0.1.0 <1.0.0", ABI: "alcor-json-v1", PublisherKeyID: "test-key",
		Capabilities: []Capability{{Type: SourceV1, Entrypoints: map[string]string{"validate": "validate", "fetch": "fetch"}}},
		ConfigSchema: json.RawMessage(`{"type":"object"}`),
		Permissions:  Permissions{Budget: Budget{Timeout: time.Second, TimeoutText: "1s", MemoryMiB: 4, MaxInputBytes: 1024, MaxOutputBytes: 1024}},
	}
}

// minimalSourceWASM returns a source/v1 module. Its fetch either returns an empty buffer or loops forever.
func minimalSourceWASM(loop bool) []byte {
	header := []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}
	types := []byte{0x01, 0x11, 0x03, 0x60, 0x01, 0x7f, 0x01, 0x7f, 0x60, 0x02, 0x7f, 0x7f, 0x01, 0x7e, 0x60, 0x02, 0x7f, 0x7f, 0x00}
	functions := []byte{0x03, 0x05, 0x04, 0x00, 0x02, 0x01, 0x01}
	memory := []byte{0x05, 0x03, 0x01, 0x00, 0x01}
	exports := []byte{0x07, 0x2f, 0x05, 0x06, 'm', 'e', 'm', 'o', 'r', 'y', 0x02, 0x00, 0x05, 'a', 'l', 'l', 'o', 'c', 0x00, 0x00, 0x07, 'd', 'e', 'a', 'l', 'l', 'o', 'c', 0x00, 0x01, 0x08, 'v', 'a', 'l', 'i', 'd', 'a', 't', 'e', 0x00, 0x02, 0x05, 'f', 'e', 't', 'c', 'h', 0x00, 0x03}
	codePayload := []byte{0x04, 0x04, 0x00, 0x41, 0x00, 0x0b, 0x02, 0x00, 0x0b, 0x04, 0x00, 0x42, 0x00, 0x0b}
	if loop {
		codePayload = append(codePayload, 0x09, 0x00, 0x03, 0x40, 0x0c, 0x00, 0x0b, 0x42, 0x00, 0x0b)
	} else {
		codePayload = append(codePayload, 0x04, 0x00, 0x42, 0x00, 0x0b)
	}
	code := append([]byte{0x0a, byte(len(codePayload))}, codePayload...)
	return append(append(append(append(append(header, types...), functions...), memory...), exports...), code...)
}

func importedFunctionWASM() []byte {
	// (module (type (func)) (import "env" "run" (func (type 0))))
	return []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00, 0x01, 0x04, 0x01, 0x60, 0x00, 0x00, 0x02, 0x0b, 0x01, 0x03, 'e', 'n', 'v', 0x03, 'r', 'u', 'n', 0x00, 0x00}
}
