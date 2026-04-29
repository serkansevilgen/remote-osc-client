BINARY_NAME=remote-osc-client
CMD_PATH=./cmd/remote-osc-client
DIST_DIR=./dist

.PHONY: all build clean test

all: clean test build

test:
	go test ./... -v

build:
	CGO_ENABLED=0 go build -o $(DIST_DIR)/$(BINARY_NAME) $(CMD_PATH)

clean:
	rm -rf $(DIST_DIR)

# Cross-compile all platforms
dist: clean
	mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -o $(DIST_DIR)/$(BINARY_NAME)-darwin-arm64 $(CMD_PATH)
	CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64  go build -o $(DIST_DIR)/$(BINARY_NAME)-darwin-amd64 $(CMD_PATH)
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64  go build -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64 $(CMD_PATH)
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64  go build -o $(DIST_DIR)/$(BINARY_NAME)-linux-arm64 $(CMD_PATH)
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm    GOARM=7 go build -o $(DIST_DIR)/$(BINARY_NAME)-linux-armv7 $(CMD_PATH)
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm    GOARM=6 go build -o $(DIST_DIR)/$(BINARY_NAME)-linux-armv6 $(CMD_PATH)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64  go build -o $(DIST_DIR)/$(BINARY_NAME)-windows-amd64.exe $(CMD_PATH)
