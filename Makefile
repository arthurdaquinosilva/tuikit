FUZZTIME ?= 30s

.PHONY: check test race fuzz demo frames

check: ## gofmt + vet + tests
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed:"; gofmt -l .; exit 1)
	go vet ./...
	go test ./...

test:
	go test ./...

race:
	go test -race ./...

fuzz: ## fuzz the SVG renderer
	go test ./ansisvg -run '^$$' -fuzz FuzzRender -fuzztime $(FUZZTIME)

demo: ## run the example app
	go run ./examples/demo

frames: ## print the demo's frames at every size
	TUIKIT_DUMP=1 go test ./examples/demo -run TestDemoFillsEverySize -count=1
