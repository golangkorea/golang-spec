# [문자](#characters)

다음 용어들은 특정 유니코드 문자 범주를 나타내기 위해 사용된다:

<pre class="ebnf">
<a id="newline">newline</a>        = /* 유니코드 코드 포인트 U+000A */ .
<a id="unicode_char">unicode_char</a>   = /* newline을 제외한 임의의 유니코드 코드 포인트 */ .
<a id="unicode_letter">unicode_letter</a> = /* "Letter"로 분류된 유니코드 코드 포인트 */ .
<a id="unicode_digit">unicode_digit</a>  = /* "Number, decimal digit"로 분류된 유니코드 코드 포인트 */ .
</pre>

[유니코드 표준 8.0](https://www.unicode.org/versions/Unicode8.0.0/)의 제4.5절 "General Category"는 문자 범주 집합을 정의한다. Go는 Letter 범주인 Lu, Ll, Lt, Lm, Lo에 속하는 모든 문자를 유니코드 알파벳 문자로 취급하고, Number 범주인 Nd에 속하는 문자를 유니코드 숫자로 취급한다.
