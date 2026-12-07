.PHONY: build test vet check run run-fake

build:
	go build ./...

test:
	go test ./...

vet:
	go vet ./...

check: vet test build

PORT ?= 8080

# Real Gemini on Vertex AI. Not built yet.
run:
	go run . -port $(PORT)

# Fake Gemini: canned words and placeholder images, no network calls.
run-fake:
	go run . -fake -port $(PORT)
