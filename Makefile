.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1532-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1532 demo
grafico:
	./bin/ara1532 grafico assets/grafico.svg
serve:
	./bin/ara1532 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1532 grafico /tmp/ara1532-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1532-grafico-check.svg
	./bin/ara1532 demo > /dev/null
	./bin/ara1532 check exemplo/contrato.json > /dev/null
clean:
	rm -f bin/.ara1532-bin
