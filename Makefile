CORE_DIR := core
BIN := $(CORE_DIR)/core
TEST := $(CORE_DIR)/testdata

.PHONY: build inspect clean

build:
	go -C $(CORE_DIR) build -o core ./cmd/core

inspect: build
	./$(BIN) inspect $(TEST)/"$(FILE)" 

clean:
	rm -f $(BIN)