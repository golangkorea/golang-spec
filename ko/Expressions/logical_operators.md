# [논리 연산자](#logical-operators)

논리 연산자는 [불리언](/Types/boolean_types.html) 값에 적용되며 피연산자와 같은 타입의 결과를 반환한다. 왼쪽 피연산자가 평가된 다음, 조건이 요구하는 경우 오른쪽 피연산자가 평가된다.

<pre class="grammar">
&amp;&amp;    conditional AND    p &amp;&amp; q  is  "if p then q else false"
||    conditional OR     p || q  is  "if p then true else q"
!     NOT                !p      is  "not p"
</pre>
