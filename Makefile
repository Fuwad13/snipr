.PHONY: gen-docs
gen-docs:
	@swag init -g cmd/api/main.go -d . && swag fmt

.PHONY: migrate-create
migrate-create:
	@if [ -z "$(name)" ]; then echo "Usage: make migrate-create name=<migration_name>"; exit 1; fi
	goose create $(name) sql

.PHONY: gen-sql
gen-sql:
	@sqlc generate