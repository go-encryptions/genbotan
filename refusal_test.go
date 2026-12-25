// SPDX-License-Identifier: BSD-3-Clause

package main

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

// A botan that fails is refused even when what it printed looks like a result.
func TestFailingBotanRefused(t *testing.T) {
	old := botan
	t.Cleanup(func() { botan = old })
	botan = os.Args[0]
	t.Setenv(fakeBotan, "fail")
	if out, err := hash("Whirlpool", []byte("msg")); err == nil || out != nil {
		t.Fatalf("hash: %q, %v", out, err)
	}

	fake(t)
	boom := errors.New("boom")
	encrypt = func(string, []byte, []byte) ([]byte, error) { return make([]byte, blockSize), boom }
	hash = func(string, []byte) ([]byte, error) { return make([]byte, 64), boom }
	for _, name := range []string{"serpent", "whirlpool"} {
		if total, err := generate(new(bytes.Buffer), algorithms[name], 1); !errors.Is(err, boom) || total != 0 {
			t.Fatalf("%s: %d vectors, %v", name, total, err)
		}
	}
}
