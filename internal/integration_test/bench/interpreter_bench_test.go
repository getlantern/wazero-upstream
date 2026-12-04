package bench

import (
	"bytes"
	"testing"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/internal/testing/binaryencoding"
	"github.com/tetratelabs/wazero/internal/testing/require"
	"github.com/tetratelabs/wazero/internal/wasm"
)

func TestInterpreterFunctionCallAllocs(t *testing.T) {
	m := newInterpreterCallModule(t)
	one, many := m.ExportedFunction("one"), m.ExportedFunction("many")
	oneAllocs := testing.AllocsPerRun(100, func() {
		_, err := one.Call(testCtx)
		require.NoError(t, err)
	})
	manyAllocs := testing.AllocsPerRun(100, func() {
		_, err := many.Call(testCtx)
		require.NoError(t, err)
	})
	require.Equal(t, oneAllocs, manyAllocs, "allocations per invocation with one vs. 64 Wasm calls")
}

func BenchmarkInterpreterFunctionCalls(b *testing.B) {
	m := newInterpreterCallModule(b)
	f := m.ExportedFunction("many")
	_, err := f.Call(testCtx)
	require.NoError(b, err)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := f.Call(testCtx); err != nil {
			b.Fatal(err)
		}
	}
}

func newInterpreterCallModule(t testing.TB) api.Module {
	t.Helper()
	r := wazero.NewRuntimeWithConfig(testCtx, wazero.NewRuntimeConfigInterpreter())
	t.Cleanup(func() {
		require.NoError(t, r.Close(testCtx))
	})

	m, err := r.Instantiate(testCtx, binaryencoding.EncodeModule(&wasm.Module{
		TypeSection:     []wasm.FunctionType{{}},
		FunctionSection: []wasm.Index{0, 0, 0},
		ExportSection: []wasm.Export{
			{Name: "one", Type: wasm.ExternTypeFunc, Index: 1},
			{Name: "many", Type: wasm.ExternTypeFunc, Index: 2},
		},
		CodeSection: []wasm.Code{
			{Body: []byte{wasm.OpcodeEnd}},
			{Body: []byte{wasm.OpcodeCall, 0, wasm.OpcodeEnd}},
			{Body: append(bytes.Repeat([]byte{wasm.OpcodeCall, 0}, 64), wasm.OpcodeEnd)},
		},
	}))
	require.NoError(t, err)
	return m
}
