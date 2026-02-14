.PHONY: build run test clean sim

BINARY_NAME=vigilance
SIM_BINARY_NAME=vigilance_sim
BRIDGE_BINARY_NAME=unity_bridge
BLENDER_BRIDGE_BINARY_NAME=blender_bridge

build:
	go build -o $(BINARY_NAME) cmd/vigilance/main.go
	go build -o $(SIM_BINARY_NAME) cmd/simulation/main.go
	go build -o $(BRIDGE_BINARY_NAME) cmd/unity_bridge/main.go
	go build -o $(BLENDER_BRIDGE_BINARY_NAME) cmd/blender_bridge/main.go

run: build
	./$(BINARY_NAME)

sim: build
	./$(SIM_BINARY_NAME)

bridge: build
	./$(BRIDGE_BINARY_NAME)

blender_bridge: build
	./$(BLENDER_BRIDGE_BINARY_NAME)

test:
	go test ./...

clean:
	rm -f $(BINARY_NAME) $(SIM_BINARY_NAME) $(BRIDGE_BINARY_NAME) $(BLENDER_BRIDGE_BINARY_NAME)
	go clean
