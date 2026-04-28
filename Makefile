.PHONY: setup keys deploy run dashboard build-go build-dashboard clean

setup:
	go mod tidy
	cd dashboard && npm install

keys:
	go run cmd/keygen/main.go

deploy:
	go run cmd/deploy/main.go

run:
	go run cmd/oracle/main.go

dashboard:
	cd dashboard && npm run dev

build-go:
	go build -o bin/oracle ./cmd/oracle/

build-dashboard:
	cd dashboard && npm run build

clean:
	rm -f bin/oracle audit.log
	cd dashboard && rm -rf dist node_modules
