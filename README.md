# genbotan

Writes the differential test corpora of the go-encryptions modules from the
[Botan](https://botan.randombit.net/) command line. The corpora are committed in
each module (`testdata/botan-diff.vec`) and read by its tests, so only
regenerating them needs Botan.

```sh
go run github.com/go-encryptions/genbotan@latest <algorithm> [-n count] [-o testdata/botan-diff.vec]
```

A module pins the version in a `go:generate` line, without requiring this module
in its `go.mod`:

```go
//go:generate go run github.com/go-encryptions/genbotan@v0.1.0 camellia
```

| algorithm    | contents                              | default count         |
|--------------|---------------------------------------|-----------------------|
| `camellia`   | one block per key, 128/192/256-bit    | 250 per key size      |
| `serpent`    | one block per key, 128/192/256-bit    | 250 per key size      |
| `twofish`    | one block per key, key sizes cycling  | 600                   |
| `kuznyechik` | one block per key, 256-bit            | 500                   |
| `streebog`   | Streebog-256 and Streebog-512 digests | 500 per digest size   |
| `whirlpool`  | Whirlpool digests                     | 500                   |

Keys, blocks and messages come from a fixed-seed PRNG: a rerun with the same
Botan rewrites the same file. The first keys of a series are all zero bytes,
then all `0xff`; hash messages of length 0 to 199 come before the random
lengths. With Botan 3.14.1 the six corpora are byte for byte those the modules
already carried, apart from the header line.

The keys are test data, so they are passed to `botan` as command-line
arguments. Do not reuse this code with a secret key.

## License

BSD-3-Clause.
