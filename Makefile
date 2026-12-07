.PHONY: test lint demo

RUN = go run ./plugin/scripts
SNAPS = examples/snapshots

test:
	test -z "$$(gofmt -l plugin tests examples)"
	go vet ./...
	go test -race ./...

lint:
	claude plugin validate ./plugin --strict
	claude plugin validate . --strict

# cortex holds a module back on purpose, so -fail exits 1 there. cilium
# must stay quiet under -fail.
demo:
	$(RUN) -load $(SNAPS)/cortex
	$(RUN) -fail -load $(SNAPS)/cortex > /dev/null || test $$? -eq 1
	$(RUN) -fail -load $(SNAPS)/cilium
