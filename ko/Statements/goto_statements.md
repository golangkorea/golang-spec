# [goto 문](#goto-statements)

"goto" 문은 같은 함수 내에서 해당하는 라벨이 붙은 문으로 제어를 옮긴다.

<pre class="ebnf">
<a id="GotoStmt">GotoStmt</a> = "goto" <a href="/Statements/labeled_statements.html#Label">Label</a> .
</pre>

```go
goto Error
```

"goto" 문을 실행할 때 goto 지점의 [범위](/Declarations%20and%20scope/)에 이미 존재하지 않았던 변수가 범위 안으로 들어오게 해서는 안 된다. 예를 들어 다음 예제는:

```go
	goto L  // 허용되지 않음
	v := 3
L:
```

라벨 `L`로의 점프가 `v`의 생성을 건너뛰므로 오류가 된다.

[블록](/Blocks/) 바깥에 있는 "goto" 문은 그 블록 안에 있는 라벨로 점프할 수 없다. 예를 들어 다음 예제는:

```go
if n%2 == 1 {
	goto L1
}
for n > 0 {
	f()
	n--
L1:
	f()
	n--
}
```

라벨 `L1`은 "for" 문의 블록 안에 있지만 `goto`는 그렇지 않으므로 오류가 된다.
