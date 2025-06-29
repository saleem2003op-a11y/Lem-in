run:
	go run cmd/lem-in/main.go $(ARGS)

build:
	go build -o ./lem-in cmd/lem-in/main.go

clean:
	rm ./lem-in