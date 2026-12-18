# [continue 문](#continue-statements)

"continue" 문은 제어를 루프 블록의 끝으로 진행시킴으로써 가장 안쪽의 둘러싸고 있는 ["for" 루프](/Statements/for_statements.html)의 다음 반복을 시작한다. 이 "for" 루프는 반드시 같은 함수 내에 있어야 한다.

<pre class="ebnf">
<a id="ContinueStmt">ContinueStmt</a> = "continue" [ <a href="/Statements/labeled_statements.html#Label">Label</a> ] .
</pre>

라벨이 있는 경우, 이는 자신을 둘러싸고 있는 "for" 문의 라벨이어야 하며, 해당 문의 실행이 진행된다.

```go
RowLoop:
	for y, row := range rows {
		for x, data := range row {
			if data == endOfRow {
				continue RowLoop
			}
			row[x] = data + bias(x, y)
		}
	}
```
