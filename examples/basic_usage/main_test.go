//go:build !windows

package main

// Example runs the program and checks everything it prints, so a change to
// go-dt that alters what this example shows fails go test here. Windows joins
// paths with backslashes, so main_windows_test.go checks its output there.
func Example() {
	main()
	// Output:
	// Directory path: /usr/local/bin
	// Filename: config.json
	// Filepath: /etc/config/settings.conf
	// Joined path (method): /usr/local/bin/config.json
	// Joined path (function): /usr/local/bin/config.json
	//
	// Basic go-dt types demonstration complete!
}
