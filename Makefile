CORE_DIR := core
BIN := $(CORE_DIR)/core
TEST := $(CORE_DIR)/testdata
CLI_DIR  := cli
VENV     := $(CLI_DIR)/.venv
PY       := $(VENV)/bin/python
PIP      := $(VENV)/bin/pip

.PHONY: build inspect clean

build:
	go -C $(CORE_DIR) build -o core ./cmd/core

api:
	GPVCS_ADDR=:8080 go -C $(CORE_DIR) run ./cmd/api

inspect: build
	./$(BIN) inspect $(TEST)/"$(FILE)" 

venv:
	python3 -m venv $(VENV)
	$(PIP) install --upgrade pip

install-cli: venv
	$(PIP) install -e $(CLI_DIR)
	
diff: build
	./$(BIN) diff $(TEST)/"$(OLD)" $(TEST)/"$(NEW)"

clean:
	rm -f $(BIN)