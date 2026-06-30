run:
	go run ./main.go

test:
	go test ./...

swag:
	swag init -g main.go --output docs --parseDependency --parseInternal

.PHONY: swag
