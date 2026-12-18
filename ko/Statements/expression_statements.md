# [식 문](#expression-statements)

특정한 내장 함수를 제외하고, 함수와 메서드 [호출](/Expressions/calls.html) 및 [수신 연산](/Expressions/receive_operator.html)은 문 맥락에 나타날 수 있다. 이러한 문은 괄호로 묶을 수 있다.

<pre class="ebnf">
<a id="ExpressionStmt">ExpressionStmt</a> = <a href="/Expressions/operators.html#Expression">Expression</a> .
</pre>

다음 내장 함수들은 문 맥락에서 허용되지 않는다:

```go
append cap complex imag len make max min new real
unsafe.Add unsafe.Alignof unsafe.Offsetof unsafe.Sizeof unsafe.Slice unsafe.SliceData unsafe.String unsafe.StringData
```

```go
h(x+y)
f.Close()
<-ch
(<-ch)
len("foo")  // len이 내장 함수라면 허용되지 않음
```
