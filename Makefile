.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara890-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara890 demo

grafico:
	./bin/ara890 grafico assets/grafico.svg

serve:
	./bin/ara890 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara890 grafico /tmp/ara890-grafico-check.svg
	diff assets/grafico.svg /tmp/ara890-grafico-check.svg
	./bin/ara890 demo > /dev/null
	./bin/ara890 planejar exemplo/projeto-demo.json > /dev/null
	./bin/ara890 diagrama tsuru /tmp/ara890-diagrama.svg > /dev/null
	./bin/ara890 caixa 8 6 4 --svg /tmp/ara890-caixa.svg > /dev/null

clean:
	rm -f bin/.ara890-bin
