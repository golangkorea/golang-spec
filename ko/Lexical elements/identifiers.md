# [식별자](#identifiers)

식별자는 변수나 타입과 같은 프로그램 개체에 이름을 붙인다. 식별자는 하나 이상의 알파벳 문자와 숫자의 시퀀스이다. 식별자의 첫 번째 문자는 알파벳 문자여야 한다.

<pre class="ebnf">
<a id="identifier">identifier</a> = <a href="/Source%20code%20representation/letters_and_digits.html#letter">letter</a> { <a href="/Source%20code%20representation/letters_and_digits.html#letter">letter</a> | <a href="/Source%20code%20representation/characters.html#unicode_digit">unicode_digit</a> } .
</pre>

```go
a
_x9
ThisVariableIsExported
αβ
```

일부 식별자는 [미리 선언되어](/Declarations%20and%20scope/predeclared_identifiers.html) 있다.
