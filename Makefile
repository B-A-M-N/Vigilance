.PHONY: build run test clean sim

BINARY_NAME=vigilance
SIM_BINARY_NAME=vigilance_sim

build:
	go build -o $(BINARY_NAME) cmd/vigilance/main.go
	go build -o $(SIM_BINARY_NAME) cmd/simulation/main.go

run: build
	./$(BINARY_NAME)

sim: build
	./$(SIM_BINARY_NAME)

test:
	go test ./...

clean:
	rm -f $(BINARY_NAME) $(SIM_BINARY_NAME)
	go clean
