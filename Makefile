server:
	@go run .\server\main\main.go
cli:
	@go run .\cli\main\main.go

.PHONY: server cli