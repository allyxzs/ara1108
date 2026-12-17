.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1108-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1108 demo
grafico:
	./bin/ara1108 grafico assets/grafico.svg
serve:
	./bin/ara1108 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1108 grafico /tmp/ara1108-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1108-grafico-check.svg
	./bin/ara1108 demo > /dev/null
	./bin/ara1108 plan exemplo/sessao.json > /dev/null
clean:
	rm -f bin/.ara1108-bin
