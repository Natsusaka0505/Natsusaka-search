.PHONY: up es kibana down model embedding-native import compare api web build test

GO ?= go
# Let the selected Go executable locate its own compiler (also works with mise).
GO_RUN = env -u GOROOT $(GO)

# Older Go linkers need an explicit build ID flag to emit Mach-O LC_UUID.
ifeq ($(shell uname -s),Darwin)
GO_LINK_FLAGS ?= -ldflags=-B=gobuildid
endif

up: model
	docker compose up -d --wait
	@curl -fs --retry 40 --retry-all-errors --retry-delay 2 --retry-max-time 120 --max-time 4 "http://127.0.0.1:$${SEARCH_EMBEDDING_PORT:-11435}/health" >/dev/null

es:
	docker compose up -d --wait es

es-down:
	docker compose --profile es down

kibana:
	docker compose up -d --wait kibana

kibana-down:
	docker compose --profile kibana down

model:
	@sh scripts/fetch-model.sh

embedding-native: model
	@sh scripts/start-native-embeddings.sh

import:
	@cd backend && $(GO_RUN) run $(GO_LINK_FLAGS) ./cmd/import $(ARGS)

compare:
	@cd backend && $(GO_RUN) run $(GO_LINK_FLAGS) ./cmd/import --strategy document $(ARGS)

api:
	cd backend && $(GO_RUN) run $(GO_LINK_FLAGS) ./cmd/api

web:
	npm --prefix frontend run dev

build:
	npm --prefix frontend run build
	mkdir -p bin
	cd backend && $(GO_RUN) build $(GO_LINK_FLAGS) -o ../bin/natsusaka-search ./cmd/api

test:
	cd backend && $(GO_RUN) test $(GO_LINK_FLAGS) ./...
