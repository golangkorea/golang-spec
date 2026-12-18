# [Continue statements](#continue-statements)

A "continue" statement begins the next iteration of the innermost enclosing ["for" loop](/Statements/for_statements.html) by advancing control to the end of the loop block. The "for" loop must be within the same function.

<pre class="ebnf">
<a id="ContinueStmt">ContinueStmt</a> = "continue" [ <a href="/Statements/labeled_statements.html#Label">Label</a> ] .
</pre>

If there is a label, it must be that of an enclosing "for" statement, and that is the one whose execution advances.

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
