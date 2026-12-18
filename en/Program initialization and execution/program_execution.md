# [Program execution](#program-execution)

A complete program is created by linking a single, unimported package called the *main package* with all the packages it imports, transitively. The main package must have package name `main` and declare a function `main` that takes no arguments and returns no value.

```go
func main() { … }
```

Program execution begins by [initializing the program](/Program%20initialization%20and%20execution/program_initialization.html) and then invoking the function `main` in package `main`. When that function invocation returns, the program exits. It does not wait for other (non-`main`) goroutines to complete.
