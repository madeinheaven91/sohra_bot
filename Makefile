include .env
export $(shell sed 's/=.*//' .env)

.PHONY: psql

psql:
	@docker exec -it memedb-pg psql -U ${POSTGRES_USER} -d ${POSTGRES_DB}
