# [표기법](#notation)

문법은 확장 배커스-나우르 표기법(Extended Backus-Naur Form, EBNF)의 [변형](https://en.wikipedia.org/wiki/Wirth_syntax_notation)을 사용하여 명시된다:

<pre class="grammar">
Syntax      = { Production } .
Production  = production_name "=" [ Expression ] "." .
Expression  = Term { "|" Term } .
Term        = Factor { Factor } .
Factor      = production_name | token [ "…" token ] | Group | Option | Repetition .
Group       = "(" Expression ")" .
Option      = "[" Expression "]" .
Repetition  = "{" Expression "}" .
</pre>

생성 규칙(production)은 항(term)과 다음 연산자들을 우선순위가 높아지는 순서대로 조합하여 구성한 식이다:

<pre class="grammar">
|   alternation
()  grouping
[]  option (0 or 1 times)
{}  repetition (0 to n times)
</pre>

어휘적(종단, terminal) 토큰을 식별하기 위해 소문자로 된 생성 규칙 이름이 사용된다. 비종단 기호(non-terminal)는 CamelCase로 표기한다. 어휘 토큰은 큰따옴표 `""` 또는 역따옴표 `` `` ``로 묶는다.

`a … b` 형식은 `a`부터 `b`까지의 문자 집합을 선택지로 나타낸다. 가로 줄임표 `…`는 명세의 다른 곳에서 더 이상 구체화하지 않는 다양한 열거나 코드 조각을 비공식적으로 나타내는 데에도 사용된다. (세 문자 `...`와 달리) 문자 `…`는 Go 언어의 토큰이 아니다.

[[Go 1.xx](/Appendix/language_versions.html)] 형태의 링크는 설명된 언어 기능(또는 그 일부)이 언어 버전 1.xx에서 변경되었거나 추가되었음을 나타내므로 빌드하려면 최소한 해당 언어 버전이 필요하다. 자세한 내용은 [부록](/Appendix/)의 [연결된 절](/Appendix/language_versions.html)을 참조한다.
