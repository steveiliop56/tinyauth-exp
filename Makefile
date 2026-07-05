.PHONY: plugin main

plugin:
	go build -o ./plugin/provider ./plugin/provider.go

main:
	go build -o main

run: plugin main
	./main -plugin ./plugin/provider