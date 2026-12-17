.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara1004-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara1004 demo

grafico:
	./bin/ara1004 grafico assets/grafico.svg

serve:
	./bin/ara1004 serve

assets:
	python3 tools/make_assets.py
	./bin/ara1004 grafico assets/grafico.svg

check: test
	./bin/ara1004 grafico /tmp/ara1004-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1004-grafico-check.svg
	./bin/ara1004 demo > /dev/null
	./bin/ara1004 simulate exemplo/river-example.json > /dev/null
	./bin/ara1004 --version

clean:
	rm -f bin/.ara1004-bin
