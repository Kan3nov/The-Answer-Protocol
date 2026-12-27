server:
	@go run ./server/main
tui:
	@go run ./tui/main
.PHONY: server tui test race
