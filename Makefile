MIGRATIONS_FOLDER = migrations

# you should add OOJ_POSTGRES_URL as an environment variable to use the migrate commands
# maybe you would like to add it at ~/.bashrc?

.PHONY: migrate-up
migrate-up:
	migrate -path $(MIGRATIONS_FOLDER) -database $$OOJ_POSTGRES_URL -verbose up

.PHONY: migrate-down
migrate-down:
	migrate -path $(MIGRATIONS_FOLDER) -database $$OOJ_POSTGRES_URL -verbose down

.PHONY: migrate-create
migrate-create:
	migrate -verbose create -ext sql -dir $(MIGRATIONS_FOLDER) $(name)