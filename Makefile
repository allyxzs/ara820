# ARA 820 — Arquitetura Conceitual
.PHONY: build test demo programa planta memorial grafico serve assets check clean

build:
	go build -o bin/.ara820-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara820 demo

programa:
	./bin/ara820 programa --quartos 3 --terreno 300

planta:
	./bin/ara820 planta --saida planta.svg

memorial:
	./bin/ara820 memorial

grafico:
	./bin/ara820 grafico assets/grafico.svg

serve:
	./bin/ara820 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara820 grafico /tmp/ara820-grafico-check.svg
	diff assets/grafico.svg /tmp/ara820-grafico-check.svg
	./bin/ara820 demo > /dev/null

clean:
	rm -f bin/.ara820-bin planta.svg
