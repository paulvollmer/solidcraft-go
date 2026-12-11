.PHONY: gen
gen:
	@ go generate

run-example-simple:
	@ cd examples/simple && go build && ./simple

clean:
	@ rm -f commands.json
	@ rm -f commands.gen.go
	@ rm -f examples/simple/mounting_plate.sc
	@ rm -f examples/simple/mounting_plate.sc.bak
	@ rm -f examples/simple/mounting_plate.step
	@ rm -f examples/simple/simple
