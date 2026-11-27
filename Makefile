.PHONY: test

run-server:
	go run cmd/server/main.go

run-client:
	go run cmd/client/main.go

test:
ifeq ($(filter %_test.go,$(MAKECMDGOALS)),)
	go test -v -race ./internal/... ./tests/...
else
	@:
endif

%_test.go: FORCE
	@set -e; \
	if [ -f "$@" ]; then \
		file="$@"; \
	else \
		file="$$(find . -type f -name "$@" ! -path "./.git/*")"; \
		if [ -z "$$file" ]; then \
			echo "файл не найден: $@"; \
			exit 1; \
		fi; \
		n="$$(printf "%s\n" "$$file" | wc -l | tr -d " ")"; \
		if [ "$$n" -ne 1 ]; then \
			echo "несколько файлов $@:"; \
			printf "%s\n" "$$file"; \
			exit 1; \
		fi; \
	fi; \
	dir="$$(dirname "$$file")"; \
	sources="$$(find "$$dir" -maxdepth 1 -type f -name "*.go" ! -name "*_test.go")"; \
	go test -v -race $$file $$sources

.PHONY: FORCE
FORCE:
