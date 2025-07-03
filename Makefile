run: # made for testing purposes uses only the "file" file
	go run cmd/lem-in/main.go file

build:
	go build -o ./lem-in cmd/lem-in/main.go

clean:
	rm ./lem-in