.PHONY: gen
gen:
	@ go generate ./...

.PHONY: test
test:
	@ go test ./...

build: build-examples
build-examples:
	@ cd ./examples/DIN-125 && go build
	@ cd ./examples/gt2-20t && go build
	@ cd ./examples/nema17 && go build
	@ cd ./examples/nema17-gt2 && go build
	@ cd ./examples/simple && go build

clear: clear-gen clear-examples
clear-gen:
	@ rm -f commands.json
	@ rm -f commands/*/*.gen.go
	@ rm -f design/*.gen.go

clear-examples:
	@ rm -f examples/*/*.sc
	@ rm -f examples/*/*.sc.bak
	@ rm -f examples/*/*.step
	@ rm -f examples/DIN-125/DIN-125
	@ rm -f examples/gt2-20t/gt2-20t
	@ rm -f examples/nema17/nema17
	@ rm -f examples/nema17-gt2/nema17-gt2
	@ rm -f examples/simple/simple
