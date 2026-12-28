.PHONY: test
test:
	go test ./...
	node --test web/*.test.mjs
