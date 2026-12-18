# [fallthrough 문](#fallthrough-statements)

"fallthrough" 문은 [식 "switch" 문](/Statements/switch_statements.html#expression-switches)에서 다음 case 절의 첫 번째 문으로 제어를 옮긴다. 이는 그러한 절에서 마지막으로 오는 비어 있지 않은 문으로만 사용될 수 있다.

<pre class="ebnf">
<a id="FallthroughStmt">FallthroughStmt</a> = "fallthrough" .
</pre>
