CORE_DIR := core
BIN := $(CORE_DIR)/core
TEST := $(CORE_DIR)/testdata

.PHONY: build inspect clean

build:
	go -C $(CORE_DIR) build -o core ./cmd/core

api:
	GPVCS_ADDR=:8080 go -C $(CORE_DIR) run ./cmd/api

inspect: build
	./$(BIN) inspect $(TEST)/"$(FILE)" 

diff: build
	./$(BIN) diff $(TEST)/"$(OLD)" $(TEST)/"$(NEW)"

clean:
	rm -f $(BIN)