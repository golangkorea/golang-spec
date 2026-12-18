# [블록](#blocks)

*블록(block)*은 짝이 맞는 중괄호(`{ }`) 안에 들어 있는 (비어 있을 수도 있는) 일련의 선언과 문이다.

<pre class="ebnf">
<a id="Block">Block</a>         = "{" <a href="#StatementList">StatementList</a> "}" .
<a id="StatementList">StatementList</a> = { <a href="/Statements/#Statement">Statement</a> ";" } .
</pre>

소스 코드의 명시적 블록 외에도 다음과 같은 암묵적 블록들이 있다:

1. *유니버스 블록(universe block)*은 모든 Go 소스 텍스트를 포괄한다.
2. 각 [패키지](/Packages/)는 해당 패키지의 모든 Go 소스 텍스트를 포함하는 *패키지 블록(package block)*을 가진다.
3. 각 파일은 해당 파일 안의 모든 Go 소스 텍스트를 포함하는 *파일 블록(file block)*을 가진다.
4. 각 ["if"](/Statements/if_statements.html), ["for"](/Statements/for_statements.html), 그리고 ["switch"](/Statements/switch_statements.html) 문은 자체적인 암묵적 블록 안에 있는 것으로 간주한다.
5. ["switch"](/Statements/switch_statements.html) 또는 ["select"](/Statements/select_statements.html) 문의 각 절(clause)은 암묵적 블록으로 동작한다.

블록은 중첩되며 [범위 지정(scoping)](/Declarations%20and%20scope/)에 영향을 미친다.
