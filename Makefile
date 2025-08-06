build : 
 go buld -o bin/ChordHelp

run : build 
 ./bin/ChordHelp

test: 
 go test -v ./...

 