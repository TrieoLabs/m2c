.PHONY: build run test clean docker-up docker-down

build:
	go build ./...

run: build
	go run ./cmd/m2c

test:
	go test -v ./...

clean:
	rm -f m2c

docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down
