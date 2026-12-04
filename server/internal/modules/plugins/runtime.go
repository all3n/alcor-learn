package plugins

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

const wasmPageBytes = 64 * 1024

// Runtime compiles verified packages in isolated wazero runtimes.
type Runtime struct{}

// LoadedPlugin owns compiled code and must be closed when a version is retired.
type LoadedPlugin struct {
	manifest Manifest
	runtime  wazero.Runtime
	compiled wazero.CompiledModule
	close    sync.Once
}

func (Runtime) Load(ctx context.Context, pkg VerifiedPackage) (*LoadedPlugin, error) {
	pages := (pkg.Manifest.Permissions.Budget.MemoryMiB*1024*1024 + wasmPageBytes - 1) / wasmPageBytes
	config := wazero.NewRuntimeConfig().WithCloseOnContextDone(true).WithMemoryLimitPages(pages)
	runtime := wazero.NewRuntimeWithConfig(ctx, config)
	compiled, err := runtime.CompileModule(ctx, pkg.WASM)
	if err != nil {
		_ = runtime.Close(ctx)
		return nil, fmt.Errorf("compile WASM: %w", err)
	}
	if err := validateModule(pkg.Manifest, compiled); err != nil {
		_ = compiled.Close(ctx)
		_ = runtime.Close(ctx)
		return nil, err
	}
	return &LoadedPlugin{manifest: pkg.Manifest, runtime: runtime, compiled: compiled}, nil
}

func validateModule(manifest Manifest, compiled wazero.CompiledModule) error {
	if len(compiled.ImportedFunctions()) > 0 || len(compiled.ImportedMemories()) > 0 {
		return fmt.Errorf("WASM imports are denied until explicitly provided by the host")
	}
	if _, ok := compiled.ExportedMemories()["memory"]; !ok {
		return fmt.Errorf("WASM must export memory")
	}
	functions := compiled.ExportedFunctions()
	if err := requireFunction(functions, "alloc", []api.ValueType{api.ValueTypeI32}, []api.ValueType{api.ValueTypeI32}); err != nil {
		return err
	}
	if err := requireFunction(functions, "dealloc", []api.ValueType{api.ValueTypeI32, api.ValueTypeI32}, nil); err != nil {
		return err
	}
	for _, capability := range manifest.Capabilities {
		for logicalName, exportedName := range capability.Entrypoints {
			if err := requireFunction(functions, exportedName, []api.ValueType{api.ValueTypeI32, api.ValueTypeI32}, []api.ValueType{api.ValueTypeI64}); err != nil {
				return fmt.Errorf("%s entrypoint %q: %w", logicalName, exportedName, err)
			}
		}
	}
	return nil
}

func requireFunction(functions map[string]api.FunctionDefinition, name string, params, results []api.ValueType) error {
	definition, ok := functions[name]
	if !ok {
		return fmt.Errorf("missing exported function %q", name)
	}
	if !equalTypes(definition.ParamTypes(), params) || !equalTypes(definition.ResultTypes(), results) {
		return fmt.Errorf("exported function %q has an invalid signature", name)
	}
	return nil
}

func equalTypes(left, right []api.ValueType) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

// Invoke calls one JSON ABI entrypoint in a fresh module instance.
func (p *LoadedPlugin) Invoke(ctx context.Context, exportedName string, input []byte) ([]byte, error) {
	budget := p.manifest.Permissions.Budget
	if uint32(len(input)) > budget.MaxInputBytes {
		return nil, fmt.Errorf("plugin input exceeds limit")
	}
	callCtx, cancel := context.WithTimeout(ctx, budget.Timeout)
	defer cancel()
	instance, err := p.runtime.InstantiateModule(callCtx, p.compiled, wazero.NewModuleConfig().WithName(""))
	if err != nil {
		return nil, fmt.Errorf("instantiate WASM: %w", err)
	}
	defer instance.Close(context.Background())
	entrypoint := instance.ExportedFunction(exportedName)
	if entrypoint == nil {
		return nil, fmt.Errorf("entrypoint %q is not exported", exportedName)
	}
	alloc := instance.ExportedFunction("alloc")
	dealloc := instance.ExportedFunction("dealloc")
	allocated, err := alloc.Call(callCtx, uint64(len(input)))
	if err != nil {
		return nil, fmt.Errorf("allocate plugin input: %w", err)
	}
	inputPtr := uint32(allocated[0])
	if len(input) > 0 && !instance.Memory().Write(inputPtr, input) {
		return nil, fmt.Errorf("write plugin input outside memory")
	}
	defer func() {
		if _, err := dealloc.Call(context.Background(), uint64(inputPtr), uint64(len(input))); err != nil {
			slog.Warn("plugin input deallocation failed", "entrypoint", exportedName, "error", err)
		}
	}()
	result, err := entrypoint.Call(callCtx, uint64(inputPtr), uint64(len(input)))
	if err != nil {
		return nil, fmt.Errorf("call plugin entrypoint: %w", err)
	}
	outputPtr := uint32(result[0] >> 32)
	outputLen := uint32(result[0])
	if outputLen > budget.MaxOutputBytes {
		return nil, fmt.Errorf("plugin output exceeds limit")
	}
	output, ok := instance.Memory().Read(outputPtr, outputLen)
	if !ok {
		return nil, fmt.Errorf("read plugin output outside memory")
	}
	copyOutput := append([]byte(nil), output...)
	_, _ = dealloc.Call(context.Background(), uint64(outputPtr), uint64(outputLen))
	return copyOutput, nil
}

func (p *LoadedPlugin) Close(ctx context.Context) error {
	var err error
	p.close.Do(func() { err = p.runtime.Close(ctx) })
	return err
}
