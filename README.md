# L'Office

Word, Excel and PowerPoint documents, edited together in real time: a Go
server and a Flutter client ([`dart`](dart)). MIT license.

## Mounting the MCP server

The AI has no right of its own. `mcp.Config.Authorize` must check, on every
request, that the caller is a service the host authorized (`Access.Request`).
When the request names a user and a document, it must also check that
`Access.User` may read `Access.Doc`, or edit it when `Access.Write` is true, and
has agreed to have the AI do it for them. `initialize` and `tools/list` name
neither.

`Access.User` comes from the call: authenticating the service is what makes it
trustworthy. `Config.List` must return only the documents that user may open,
as `Authorize` is not asked about each. `cmd/loffice-mcp` accepts any user: it
is for local use only.

## Protocol and formats

- Edits are [trame](https://github.com/citadellefr/trame#protocol)'s: `go.mod`
  and `dart/pubspec.yaml` pin the same trame tag.
- What L'Office does not understand in a file is written back as it was read.
- `.doc`, `.ppt`, `.xlsb` and OpenDocument files are not supported; Excel 2016
  charts (chartex) are read-only.
- Files over `loffice.Limits` are refused (32 MiB as stored by default).

## Tests

```sh
go run ./tools/corpus       # without it, the corpus tests are skipped
go test ./...
(cd dart && flutter test)
tools/validate/run.sh       # what the tests rewrite, checked with the Open XML SDK
```
