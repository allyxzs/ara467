.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara467-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara467 demo

grafico:
	./bin/ara467 grafico assets/grafico.svg

serve:
	./bin/ara467 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara467 grafico /tmp/ara467-grafico-check.svg
	diff assets/grafico.svg /tmp/ara467-grafico-check.svg
	./bin/ara467 demo > /dev/null

clean:
	rm -f bin/.ara467-bin
