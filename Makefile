.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2060-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2060 demo
grafico:
	./bin/ara2060 grafico assets/grafico.svg
serve:
	./bin/ara2060 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2060 grafico /tmp/ara2060-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2060-grafico-check.svg
	./bin/ara2060 demo > /dev/null
	./bin/ara2060 lab exemplo/sistemas.json > /dev/null
clean:
	rm -f bin/.ara2060-bin
