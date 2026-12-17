.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1380-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1380 demo
grafico:
	./bin/ara1380 grafico assets/grafico.svg
serve:
	./bin/ara1380 serve
assets:
	python3 tools/make_assets.py
check: test
	@tmp=$$(mktemp); ./bin/ara1380 grafico $$tmp && diff assets/grafico.svg $$tmp; rm -f $$tmp
	./bin/ara1380 demo > /dev/null
	./bin/ara1380 curate exemplo/acervo.json > /dev/null
clean:
	rm -f bin/.ara1380-bin
