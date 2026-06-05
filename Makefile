.PHONY: generate build run clean docker-build docker-run favicon

favicon:
	go run cmd/genfavicon/main.go

generate:
	go tool templ generate ./templates/...

build: generate
	go build -o bin/app .

run: generate
	go run .

clean:
	rm -rf bin data

docker-build:
	docker build -t babben-schlafen-tracken .

docker-run:
	docker run -p 8080:8080 -v $(PWD)/data:/app/data babben-schlafen-tracken
