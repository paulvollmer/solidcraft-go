.PHONY: gen
gen:
	@ go generate

gen-commands-json:
	@ solidcraft-cli commands --schemas > commands.json

run-example-simple:
	@ cd examples/simple && go build && ./simple

clean:
	@ rm -f commands.json
	@ rm -rf commands
	@ rm -f design_*.gen.go
	@ rm -f design/*.gen.go
	@ rm -rf commands
	@ rm -f examples/simple/mounting_plate.sc
	@ rm -f examples/simple/mounting_plate.sc.bak
	@ rm -f examples/simple/mounting_plate.step
	@ rm -f examples/simple/simple
