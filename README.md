# vstore-go

A small, dependency-free vector store for experiments that do not justify a
service. Vectors live in memory, persist to one JSON document, and are ranked
by cosine similarity. It targets a few thousand vectors of a few dimensions,
such as embeddings derived from log archives.

## Behaviour

- `put` inserts or replaces a vector; the first write fixes the dimensionality.
- Later writes with a different length are rejected instead of truncated.
- Zero-magnitude vectors are refused at search time, not at insert time.
- `search` returns the top k hits, with ties broken by ascending id.
- Entries are serialised in sorted id order so the file diffs cleanly.

## Usage

```sh
git clone https://github.com/ravel-gwElB/vstore-go
cd vstore-go
go build -o vstore .

printf '[0.12, 0.88, 0.31]\n' > vec.json
./vstore put baseline vec.json
./vstore search --top 2 vec.json
```

The query output is a JSON array ordered by descending score:

```json
[
  {
    "id": "baseline",
    "score": 1
  }
]
```

## Known limits

- Every query scans the whole store; no approximate index is built.
- Each `put` rewrites the JSON document in full.
- Dimensionality is fixed per store file and cannot be widened later.
- There is no concurrency control beyond whole-file replacement.

## Tests

```sh
go test ./...
```

The suite is table driven and covers parsing, dimension checks, ranking, and
save/load round trips.
