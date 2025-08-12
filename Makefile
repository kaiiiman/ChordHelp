build: 
	go build -o bin/ChordHelp 

run: build 
	./bin/ChordHelp

test: 
	go test -v ./...

 