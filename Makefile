build: 
	go build -o bin/ChordHelp ./cmd


run: build 
	./bin/ChordHelp ./cmd


test: 
	go test -v ./...

 