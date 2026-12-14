.PHONY: test demo grafico build serve clean

test:
	go vet ./...
	go test ./...

demo:
	./bin/ara408 demo

grafico:
	./bin/ara408 grafico > assets/grafico.svg

build:
	mkdir -p build
	go build -o build/ara408 .

serve:
	./bin/ara408 serve

clean:
	rm -rf build
