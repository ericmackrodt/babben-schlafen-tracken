.PHONY: generate build run clean

generate:
	go tool templ generate ./templates/...

build: generate
	go build -o bin/app .

run: generate
	go run .

clean:
	rm -rf bin data
