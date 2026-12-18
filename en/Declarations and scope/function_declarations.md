# [Function declarations](#function-declarations)

A function declaration binds an identifier, the *function name*, to a function.

<pre class="ebnf">
<a id="FunctionDecl">FunctionDecl</a> = "func" <a href="#FunctionName">FunctionName</a> [ <a href="/Declarations%20and%20scope/type_parameter_declarations.html#TypeParameters">TypeParameters</a> ] <a href="/Types/function_types.html#Signature">Signature</a> [ <a href="#FunctionBody">FunctionBody</a> ] .
<a id="FunctionName">FunctionName</a> = <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> .
<a id="FunctionBody">FunctionBody</a> = <a href="/Blocks/#Block">Block</a> .
</pre>

If the function's [signature](/Types/function_types.html) declares result parameters, the function body's statement list must end in a [terminating statement](/Statements/terminating_statements.html).

```go
func IndexRune(s string, r rune) int {
	for i, c := range s {
		if c == r {
			return i
		}
	}
	// invalid: missing return statement
}
```

If the function declaration specifies [type parameters](/Declarations%20and%20scope/type_parameter_declarations.html), the function name denotes a *generic function* [[Go 1.18](/Appendix/language_versions.html#go-118)]. A generic function must be [instantiated](/Expressions/instantiations.html) before it can be called or used as a value.

```go
func min[T ~int|~float64](x, y T) T {
	if x < y {
		return x
	}
	return y
}
```

A function declaration without type parameters may omit the body. Such a declaration provides the signature for a function implemented outside Go, such as an assembly routine.

```go
func flushICache(begin, end uintptr)  // implemented externally
```
