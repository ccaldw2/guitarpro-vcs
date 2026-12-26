CORE_DIR := core
BIN      := $(CORE_DIR)/core
TEST     := $(CORE_DIR)/testdata
CLI_DIR  := cli
VENV     := $(CLI_DIR)/.venv
PY       := $(VENV)/bin/python
PIP      := $(VENV)/bin/pip
API_URL  := http://127.0.0.1:8080

FILE ?= 25.gp
OLD  ?= 25.gp
NEW  ?= 25_music_edit.gp

.PHONY: build api inspect diff venv install-cli clean

build:
	go -C $(CORE_DIR) build -o core ./cmd/core

api:
	GPVCS_ADDR=:8080 go -C $(CORE_DIR) run ./cmd/api

venv:
	python3 -m venv $(VENV)
	$(PIP) install --upgrade pip

install-cli: venv
	$(PIP) install -e $(CLI_DIR)

inspect:
	GPVCS_API_URL=$(API_URL) $(PY) -m gpvcs.main inspect "$(TEST)/$(FILE)"

diff:
	GPVCS_API_URL=$(API_URL) $(PY) -m gpvcs.main diff "$(TEST)/$(OLD)" "$(TEST)/$(NEW)"

clean:
	rm -f $(BIN)