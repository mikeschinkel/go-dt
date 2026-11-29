package main

// Example runs the program and checks everything it prints, so a change to
// go-dt or to the adapters that alters how a domain is classified fails go
// test here.
func Example() {
	main()
	// Output:
	// foo.cromulent    rejected: unlisted public suffix
	// foo.github.io    accepted as foo.github.io
	// example.co.uk    accepted as example.co.uk
	// co.uk            rejected: is a public suffix
	// bücher.de        accepted as xn--bcher-kva.de
	// bücher.example   rejected: unlisted public suffix
	// bücher.example   accepted as xn--bcher-kva.example (with AcceptedSuffixes: example)
}
