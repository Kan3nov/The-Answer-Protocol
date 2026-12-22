server:
	@go run .\server\main\main.go
tui:
	@go run .\tui\main\main.go

.PHONY: server tui