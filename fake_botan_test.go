// SPDX-License-Identifier: BSD-3-Clause

package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

// fakeBotan is the environment variable that turns this test binary into a
// stand-in for the botan command, so the real runners are tested without it.
const fakeBotan = "GENBOTAN_FAKE_BOTAN"

func TestMain(m *testing.M) {
	mode := os.Getenv(fakeBotan)
	if mode == "" {
		os.Exit(m.Run())
	}
	if mode != "silent" {
		// Echo the arguments, then standard input.
		in, _ := io.ReadAll(os.Stdin)
		if os.Args[1] == "hash" {
			fmt.Printf("%X -\n", append([]byte(os.Args[2]+":"), in...))
		} else {
			fmt.Printf("%s|%s", strings.Join(os.Args[1:], " "), in)
		}
	}
	if mode == "fail" {
		os.Exit(1)
	}
	os.Exit(0)
}

func TestRunnerProtocol(t *testing.T) {
	old := botan
	t.Cleanup(func() { botan = old })
	botan = os.Args[0]
	t.Setenv(fakeBotan, "echo")

	out, err := encrypt("Serpent", []byte{0xab}, []byte("block"))
	want := "cipher --cipher=Serpent/CBC/NoPadding --key=ab --nonce=" + strings.Repeat("00", blockSize) + " -|block"
	if err != nil || string(out) != want {
		t.Fatalf("encrypt: %q, %v", out, err)
	}
	out, err = hash("Whirlpool", []byte("msg"))
	if err != nil || !bytes.Equal(out, []byte("--algo=Whirlpool:msg")) {
		t.Fatalf("hash: %q, %v", out, err)
	}
	t.Setenv(fakeBotan, "silent")
	if _, err := hash("Whirlpool", nil); err == nil {
		t.Fatal("empty output accepted")
	}
}
