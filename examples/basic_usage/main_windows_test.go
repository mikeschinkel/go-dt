//go:build windows

package main

// Example runs the program on Windows and checks everything it prints. The
// input paths print as written; the joined paths use backslashes, as
// filepath.Join produces on Windows. main_test.go checks the other OSes.
func Example() {
	main()
	// Output:
	// Directory path: /usr/local/bin
	// Filename: config.json
	// Filepath: /etc/config/settings.conf
	// Joined path (method): \usr\local\bin\config.json
	// Joined path (function): \usr\local\bin\config.json
	//
	// Basic go-dt types demonstration complete!
}
