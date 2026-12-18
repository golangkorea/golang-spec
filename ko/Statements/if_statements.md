# [if 문](#if-statements)

"If" 문은 불리언 식의 값에 따라 두 분기의 조건부 실행을 지정한다. 식이 참(true)으로 평가되면 "if" 분기가 실행되고, 그렇지 않으면 "else" 분기가 있는 경우 그 분기가 실행된다.

<pre class="ebnf">
<a id="IfStmt">IfStmt</a> = "if" [ <a href="/Statements/#SimpleStmt">SimpleStmt</a> ";" ] <a href="/Expressions/operators.html#Expression">Expression</a> <a href="/Blocks/#Block">Block</a> [ "else" ( <a href="#IfStmt">IfStmt</a> | <a href="/Blocks/#Block">Block</a> ) ] .
</pre>

```go
if x > max {
	x = max
}
```

식 앞에는 간단한 문이 올 수 있으며, 이는 식이 평가되기 전에 실행된다.

```go
if x := f(); x < y {
	return x
} else if x > z {
	return z
} else {
	return y
}
```
