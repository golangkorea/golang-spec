# [Expression statements](#expression-statements)

With the exception of specific built-in functions, function and method [calls](/Expressions/calls.html) and [receive operations](/Expressions/receive_operator.html) can appear in statement context. Such statements may be parenthesized.

<pre class="ebnf">
<a id="ExpressionStmt">ExpressionStmt</a> = <a href="/Expressions/operators.html#Expression">Expression</a> .
</pre>

The following built-in functions are not permitted in statement context:

```go
append cap complex imag len make max min new real
unsafe.Add unsafe.Alignof unsafe.Offsetof unsafe.Sizeof unsafe.Slice unsafe.SliceData unsafe.String unsafe.StringData
```

```go
h(x+y)
f.Close()
<-ch
(<-ch)
len("foo")  // illegal if len is the built-in function
```
