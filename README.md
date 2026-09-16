# schemainfer

Infer a JSON Schema draft from JSONL samples. Each line is decoded, object keys become required only when they appear in every record, and array item schemas are merged.

```sh
go run . samples.jsonl --out schema.json
```

Build a binary when you want to keep it around:

```sh
go build -o schemainfer .
./schemainfer samples.jsonl --out schema.json
```
