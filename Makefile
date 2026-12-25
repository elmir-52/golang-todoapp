include .env
export

export PROJECT_ROOT=$(shell pwd)

.PHONY: env-up
env-up:
	@docker compose up -d todoapp-postgres

.PHONY: env-down
env-down:
	@docker compose down todoapp-postgres port-forwarder

.PHONY: env-cleanup
env-cleanup:
	@read -p "Очитстить все volume файлы окружения? Опасность утери данных. [Y/n]: " ans; \
	if [ "$$ans" = "Y" ]; then \
		docker compose down todoapp-postgres port-forwarder && \
		rm -rf ${PROJECT_ROOT}/out/pgdata && \
		echo "Файлы окружения очищены"; \
	else \
		echo "Очистка окружения отменена"; \
	fi

.PHONY: env-port-forward
env-port-forward:
	@docker compose up -d port-forwarder

.PHONY: env-port-close
env-port-close:
	@docker compose down port-forwarder

.PHONY: migrate-create
migrate-create:
	@if [ -z "$(seq)" ]; then \
		echo "Отсутствует необходимый параметр seq. Пример make migrate create seq=init"; \
		exit 1; \
	fi; \
	docker compose run --rm todoapp-postgres-migrate \
		create \
		-ext sql \
		-dir migrations \
		-seq "$(seq)"

.PHONY: migrate-up
migrate-up:
	@make migrate-action action=up

.PHONY: migrate-down
migrate-down:
	@make migrate-action action=down

.PHONY: migrate-action
migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует необходимый параметр action. Пример make migrate-action action=up"; \
		exit 1; \
	fi; \
	docker compose run --rm todoapp-postgres-migrate \
		-path /migrations \
		-database postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@todoapp-postgres:5432/${POSTGRES_DB}?sslmode=disable \
		"$(action)"

.PHONY: logs-cleanup
logs-cleanup:
	@read -p "Очистить все лог файлы? Опасность утери логов. [Y/n]: " ans; \
	if [ "$$ans" = "Y" ]; then \
		rm -rf ${PROJECT_ROOT}/out/logs && \
		echo "Файлы логов очищены"; \
	else \
		echo "Очистка логов отменена"; \
	fi

.PHONY: todoapp-run
todoapp-run:
	@export LOGGER_FOLDER=${PROJECT_ROOT}/out/logs && \
	export POSTGRES_HOST=localhost && \
	go mod tidy && \
	go run ${PROJECT_ROOT}/cmd/todoapp/main.go

.PHONY: todoapp-deploy
todoapp-deploy:
	@docker compose up -d --build todoapp

.PHONY: todoapp-undeploy
todoapp-undeploy:
	@docker compose down todoapp

.PHONY: ps
ps:
	@docker compose ps
