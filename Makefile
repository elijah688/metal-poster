.PHONY: build test vet check run run-fake

build:
	go build ./...

test:
	go test ./...

vet:
	go vet ./...

check: vet test build

PORT ?= 7666

# Real Gemini on Vertex AI. Uses your gcloud sign-in and active project:
#   gcloud auth application-default login
#   gcloud config set project YOUR_PROJECT_ID
run:
	go run . -port $(PORT)

# Fake Gemini: canned words and placeholder images, no network calls.
run-fake:
	go run . -fake -port $(PORT)
