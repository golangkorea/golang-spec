# [IncDec 문](#incdec-statements)

"++"와 "--" 문은 피연산자를 타입 없는 [상수](/Constants/) `1`만큼 증가시키거나 감소시킨다. 할당에서와 마찬가지로, 피연산자는 [주소를 취할 수](/Expressions/address_operators.html) 있거나 맵 인덱스 식이어야 한다.

<pre class="ebnf">
<a id="IncDecStmt">IncDecStmt</a> = <a href="/Expressions/operators.html#Expression">Expression</a> ( "++" | "--" ) .
</pre>

다음의 [할당문](/Statements/assignment_statements.html)들은 의미상 동등하다:

<pre class="grammar">
IncDec statement    Assignment
x++                 x += 1
x--                 x -= 1
</pre>
