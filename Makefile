.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara628-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara628 demo

grafico:
	./bin/ara628 grafico assets/grafico.svg

serve:
	./bin/ara628 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara628 grafico /tmp/ara628-grafico-check.svg
	diff assets/grafico.svg /tmp/ara628-grafico-check.svg
	./bin/ara628 demo > /dev/null

clean:
	rm -f bin/.ara628-bin
