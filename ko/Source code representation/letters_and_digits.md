# [알파벳 문자와 숫자](#letters-and-digits)

밑줄 문자 `_` (U+005F)는 소문자 알파벳으로 간주된다.

<pre class="ebnf">
<a id="letter">letter</a>        = <a href="/Source%20code%20representation/characters.html#unicode_letter">unicode_letter</a> | "_" .
<a id="decimal_digit">decimal_digit</a> = "0" … "9" .
<a id="binary_digit">binary_digit</a>  = "0" | "1" .
<a id="octal_digit">octal_digit</a>   = "0" … "7" .
<a id="hex_digit">hex_digit</a>     = "0" … "9" | "A" … "F" | "a" … "f" .
</pre>
