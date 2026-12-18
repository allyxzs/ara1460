.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1460-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1460 demo
grafico:
	./bin/ara1460 grafico assets/grafico.svg
serve:
	./bin/ara1460 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1460 grafico /tmp/ara1460-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1460-grafico-check.svg
	./bin/ara1460 demo > /dev/null
	./bin/ara1460 analyze exemplo/scenes.json > /dev/null
clean:
	rm -f bin/.ara1460-bin
