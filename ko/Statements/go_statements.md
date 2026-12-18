# [go 문](#go-statements)

"go" 문은 같은 주소 공간 내에서 독립적인 동시 제어 스레드, 즉 *고루틴(goroutine)*으로서 함수 호출의 실행을 시작한다.

<pre class="ebnf">
<a id="GoStmt">GoStmt</a> = "go" <a href="/Expressions/operators.html#Expression">Expression</a> .
</pre>

식은 함수 또는 메서드 호출이어야 하며, 괄호로 묶을 수 없다. 내장 함수의 호출은 [식 문](/Statements/expression_statements.html)과 동일한 제한을 받는다.

함수 값과 매개변수는 호출하는 고루틴에서 [평소처럼 평가되지만](/Expressions/calls.html), 일반 호출과 달리 프로그램 실행은 호출된 함수가 완료될 때까지 기다리지 않는다. 대신 함수는 새로운 고루틴에서 독립적으로 실행을 시작한다. 함수가 종료되면 그 고루틴도 함께 종료된다. 함수에 반환값이 있는 경우, 함수가 완료될 때 그 반환값들은 버려진다.

```go
go Server()
go func(ch chan<- bool) { for { sleep(10); ch <- true }} (c)
```
