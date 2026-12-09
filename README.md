# ctxpack-go

Context Packer packs retrieved snippets into a token-bounded block. It is a small Go command for RAG-style pipelines where the retrieval step returns more text than the model can accept. The packer estimates tokens from rune length, ranks snippets by an optional `score:` header, and greedily keeps the highest-scoring set that fits the budget.

## Quick start

```
git clone https://github.com/dpilutu/ctxpack-go
cd ctxpack-go
go run . snippets/ --budget 2048
```

Each `.txt` or `.md` file in the directory is one snippet. The filename becomes the snippet ID. An optional first line of `score: 0.91` sets the ranking score; the default is `1.0`.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--budget` | `2048` | Maximum estimated tokens in the packed context. |
| `--json` | `false` | Print packing metadata as JSON instead of plain text. |
| `--separator` | `---` | Text inserted between included snippets. Its tokens count against the budget. |

Exit code `0` means the pack was written. Exit code `1` means bad flags, an unreadable directory, or a malformed score header. A zero budget is valid and produces an empty context.

## Sample input

`snippets/nginx-errors.txt`:

```
score: 0.91
2024/05/12 10:03:11 [error] 412#0: *88 upstream timed out
2024/05/12 10:03:12 [error] 412#0: *88 while reading response header
```

`snippets/nginx-access.txt`:

```
score: 0.54
10.0.0.4 - - [12/May/2024:10:03:10 +0000] "GET /health HTTP/1.1" 502
```

## Sample output

```
2024/05/12 10:03:11 [error] 412#0: *88 upstream timed out
2024/05/12 10:03:12 [error] 412#0: *88 while reading response header
---
10.0.0.4 - - [12/May/2024:10:03:10 +0000] "GET /health HTTP/1.1" 502
```

Use `--json` to inspect the same decision as `Text`, `Used`, `Budget`, `Included`, and `Skipped` fields.

## How packing works

1. Read `.txt` and `.md` files, sort them by ID, and parse an optional `score:` header.
2. Estimate tokens as `(rune_count + 3) / 4` after trimming outer whitespace.
3. Sort by score descending, breaking ties by snippet ID.
4. Walk the list in order and include a snippet only when its text plus the separator fits the remaining budget.

The greedy pass is deterministic and cheap. It does not reorder text inside a snippet, split snippets, or call a tokenizer.

## Tests

```
go test ./...
```

The table tests cover token estimation, score parsing, directory filtering, separator overhead, and zero or negative budgets.
