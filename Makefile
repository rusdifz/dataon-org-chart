.PHONY: run build migrate migrate-create seed swagger-v3 setup-docs tidy test test-unit test-coverage test-pkg up down docker-build docker-push docker-up-staging docker-down-staging docker-migrate

## Run service locally (hot-reload not included, use air separately).
##   make run
run:
	go run ./cmd serve

## Build service binary.
build:
	go build -o bin/org-chart ./cmd

## Apply database migrations (up).
migrate:
	go run ./cmd migrate

## Create a new migration file.
## Usage: make migrate-create name=add_widgets
migrate-create:
	migrate create -ext sql -dir ./migrations/ $(name)

## Seed reference data.
seed:
	go run ./cmd seed

## Generate OpenAPI 3.0 docs (requires: go install github.com/swaggo/swag/v2/cmd/swag@latest)
##
## Pipeline:
##   1. swag v2 with --v3.1 emits OpenAPI 3.1 JSON + a docs.go that imports
##      github.com/swaggo/swag/v2.
##   2. Rewrite that import to the v1 path (github.com/swaggo/swag) so the Fiber
##      Swagger UI middleware (which only reads from v1's registry) picks the
##      spec up. The v1 and v2 swag.Spec / swag.Register APIs are byte-for-byte
##      identical, so the swap is safe.
##   3. Downgrade the version field from 3.1.0 to 3.0.3. The Swagger UI bundled
##      in swaggo/files/v2 only renders 3.0.x; using only 3.0-compatible
##      features keeps the relabel safe.
##   4. Run scripts/swagger-postprocess to (a) unwrap swag v2's buggy
##      `oneOf:[{type:object},{$$ref}]` body-param shape into a bare `$$ref`
##      (Swagger UI otherwise shows an empty `{}` example for every body
##      param), and (b) rebuild every `web.SwaggerResponseSuccess{data=T}`
##      success response inline so each endpoint advertises its actual T —
##      swag v2 collapses every such annotation into one shared synthetic
##      `data` schema referencing whichever T it processed last.
setup-docs:
	@srcdirs="internal/app/controller"; \
	if [ -d "internal/app/ws" ]; then srcdirs="$$srcdirs,internal/app/ws"; fi; \
	dirs="cmd,$$srcdirs,internal/app/dto,internal/shared/dto,pkg/web"; \
	echo "swag init --v3.1 -g doc.go --dir $$dirs -o docs-v3"; \
	swag init --v3.1 -g doc.go --dir "$$dirs" -o docs-v3; \
	sed -i.bak \
	  -e 's|"github.com/swaggo/swag/v2"|"github.com/swaggo/swag"|' \
	  -e 's|"openapi": "3.1.0"|"openapi": "3.0.3"|' \
	  docs-v3/docs.go docs-v3/swagger.json; \
	sed -i.bak 's|^openapi: 3.1.0$$|openapi: 3.0.3|' docs-v3/swagger.yaml; \
	rm docs-v3/docs.go.bak docs-v3/swagger.json.bak docs-v3/swagger.yaml.bak; \
	go run ./scripts/swagger-postprocess docs-v3 cmd "$$srcdirs"

swagger-v3: setup-docs

## Tidy go modules.
tidy:
	go mod tidy
