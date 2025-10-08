export PGSQL_URL=postgres://postgres:postgres@localhost:5432/vehicle_db?sslmode=disable

migrate-create:
	@ migrate create -ext sql -dir db/migrations -seq $(name)

migrate-up:
	@ migrate -database ${PGSQL_URL} -path db/migrations up

migrate-down:
	@ migrate -database ${PGSQL_URL} -path db/migrations down
