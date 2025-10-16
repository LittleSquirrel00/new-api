BACKEND_DIR = .

.PHONY: all start-backend

all: start-backend

start-backend:
	@echo "Starting backend dev server..."
	@cd $(BACKEND_DIR) && go run main.go &
