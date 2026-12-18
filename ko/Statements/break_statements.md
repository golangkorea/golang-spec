# [break 문](#break-statements)

"break" 문은 같은 함수 내에서 가장 안쪽의 ["for"](/Statements/for_statements.html), ["switch"](/Statements/switch_statements.html), 또는 ["select"](/Statements/select_statements.html) 문의 실행을 종료한다.

<pre class="ebnf">
<a id="BreakStmt">BreakStmt</a> = "break" [ <a href="/Statements/labeled_statements.html#Label">Label</a> ] .
</pre>

라벨이 있는 경우, 이는 자신을 둘러싸고 있는 "for", "switch", 또는 "select" 문의 라벨이어야 하며, 해당 문의 실행이 종료된다.

```go
OuterLoop:
	for i = 0; i < n; i++ {
		for j = 0; j < m; j++ {
			switch a[i][j] {
			case nil:
				state = Error
				break OuterLoop
			case item:
				state = Found
				break OuterLoop
			}
		}
	}
```
