.PHONY: generate generate-go generate-ts lint

generate: generate-go generate-ts

generate-go:
	buf generate

generate-ts:
	buf generate --template buf.gen.ts.yaml

lint:
	buf lint
