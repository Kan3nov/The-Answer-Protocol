# The server and the terminal client each have their own main package.
# Start the server from the project root so it can find server/config/config.yaml.
server:
# Load the game world and listen on localhost port 8000.
	@go run ./server/main

# Run this target in a second terminal for the first player.
tui:
# Connect one terminal client to the server on this computer.
	@go run ./tui/main
# Always run these commands even if a directory has the same name.
.PHONY: server tui test race
