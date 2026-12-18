# [함수 리터럴](#function-literals)

함수 리터럴은 익명 [함수](/Declarations%20and%20scope/function_declarations.html)를 나타낸다. 함수 리터럴은 타입 매개변수를 선언할 수 없다.

<pre class="ebnf">
<a id="FunctionLit">FunctionLit</a> = "func" <a href="/Types/function_types.html#Signature">Signature</a> <a href="/Declarations%20and%20scope/function_declarations.html#FunctionBody">FunctionBody</a> .
</pre>

```go
func(a, b int, z float64) bool { return a*b < int(z) }
```

함수 리터럴은 변수에 할당하거나 직접 호출할 수 있다.

```go
f := func(x, y int) int { return x + y }
func(ch chan int) { ch <- ACK }(replyChan)
```

함수 리터럴은 *클로저*이다: 둘러싼 함수에 선언된 변수를 참조할 수 있다. 그 변수들은 둘러싼 함수와 함수 리터럴 사이에서 공유되며, 접근 가능한 동안 계속 살아 남는다.
