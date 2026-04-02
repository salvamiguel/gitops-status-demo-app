VERSION ?= dev

.PHONY: run build test docker-build docker-run clean

run:
	go run main.go

build:
	CGO_ENABLED=0 go build -ldflags="-X main.Version=$(VERSION)" -o server .

test:
	go test -v -race ./...

docker-build:
	docker build --build-arg VERSION=$(VERSION) -t gitops-status-demo-app:$(VERSION) .

docker-run: docker-build
	docker run --rm -p 8080:8080 -e APP_COLOR= -e ENV=local gitops-status-demo-app:$(VERSION)

clean:
	rm -f server
