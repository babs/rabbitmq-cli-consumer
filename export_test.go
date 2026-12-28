package main

// SetExit replaces the function used to terminate the process and returns a function restoring the original.
func SetExit(f func(code int)) (restore func()) {
	original := osExit
	osExit = f

	return func() { osExit = original }
}

// Run exposes run to the tests.
var Run = run

// CheckPlatform exposes checkPlatform to the tests.
var CheckPlatform = checkPlatform

// Consume exposes consume to the tests.
var Consume = consume

// CheckConsumeError exposes checkConsumeError to the tests.
var CheckConsumeError = checkConsumeError
