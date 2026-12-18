# [룬 리터럴](#rune-literals)

룬 리터럴은 유니코드 코드 포인트를 식별하는 정수 값인 [룬 상수](/Constants/)를 나타낸다. 룬 리터럴은 `'x'`나 `'\n'`처럼 작은따옴표로 감싼 하나 이상의 문자로 표현한다. 따옴표 안에는 개행 문자와 이스케이프되지 않은 작은따옴표를 제외하면 어떤 문자든 올 수 있다. 작은따옴표로 감싼 단일 문자는 그 문자 자체의 유니코드 값을 나타내며, 백슬래시로 시작하는 여러 문자의 시퀀스는 다양한 형식으로 값을 인코딩한다.

가장 간단한 형태는 따옴표 안의 단일 문자를 나타내는 것이다. Go 소스 텍스트는 UTF-8로 인코딩된 유니코드 문자이므로, 여러 개의 UTF-8 인코딩 바이트가 단일 정수 값을 나타낼 수 있다. 예를 들어 리터럴 `'a'`는 리터럴 `a`, 유니코드 U+0061, 값 `0x61`을 나타내는 1바이트를 담는 반면, `'ä'`는 분음 기호가 붙은 `a`, U+00E4, 값 `0xe4`를 나타내는 2바이트(`0xc3` `0xa4`)를 담는다.

여러 백슬래시 이스케이프를 통해 임의의 값을 ASCII 텍스트로 인코딩할 수 있다. 정수 값을 숫자 상수로 표현하는 네 가지 방법이 있다: `\x` 뒤에 정확히 두 개의 16진수 숫자, `\u` 뒤에 정확히 네 개의 16진수 숫자, `\U` 뒤에 정확히 여덟 개의 16진수 숫자, 그리고 일반 백슬래시 `\` 뒤에 정확히 세 개의 8진수 숫자를 쓰는 방법이다. 각 경우 리터럴의 값은 해당 진법에서 그 숫자들이 나타내는 값이다.

이 표현들은 모두 정수 값을 만들어 내지만, 유효한 범위는 서로 다르다. 8진수 이스케이프는 0 이상 255 이하의 값을 나타내야 한다. 16진수 이스케이프는 구조상 이 조건을 만족한다. 이스케이프 `\u`와 `\U`는 유니코드 코드 포인트를 나타내므로 그 안에서는 일부 값이 허용되지 않으며, 특히 `0x10FFFF`를 초과하는 값과 서로게이트 반쪽(surrogate halves)이 그러하다.

백슬래시 뒤에 특정 단일 문자가 오는 이스케이프는 특별한 값을 나타낸다:

<pre class="grammar">
\a   U+0007 alert or bell
\b   U+0008 backspace
\f   U+000C form feed
\n   U+000A line feed or newline
\r   U+000D carriage return
\t   U+0009 horizontal tab
\v   U+000B vertical tab
\\   U+005C backslash
\'   U+0027 single quote  (valid escape only within rune literals)
\"   U+0022 double quote  (valid escape only within string literals)
</pre>

룬 리터럴에서 백슬래시 뒤에 인식되지 않는 문자가 오면 허용되지 않는다.

<pre class="ebnf">
<a id="rune_lit">rune_lit</a>         = "'" ( <a href="#unicode_value">unicode_value</a> | <a href="#byte_value">byte_value</a> ) "'" .
<a id="unicode_value">unicode_value</a>    = <a href="/Source%20code%20representation/characters.html#unicode_char">unicode_char</a> | <a href="#little_u_value">little_u_value</a> | <a href="#big_u_value">big_u_value</a> | <a href="#escaped_char">escaped_char</a> .
<a id="byte_value">byte_value</a>       = <a href="#octal_byte_value">octal_byte_value</a> | <a href="#hex_byte_value">hex_byte_value</a> .
<a id="octal_byte_value">octal_byte_value</a> = `\` <a href="/Source%20code%20representation/letters_and_digits.html#octal_digit">octal_digit</a> <a href="/Source%20code%20representation/letters_and_digits.html#octal_digit">octal_digit</a> <a href="/Source%20code%20representation/letters_and_digits.html#octal_digit">octal_digit</a> .
<a id="hex_byte_value">hex_byte_value</a>   = `\` "x" <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> .
<a id="little_u_value">little_u_value</a>   = `\` "u" <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> .
<a id="big_u_value">big_u_value</a>      = `\` "U" <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a>
                           <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> .
<a id="escaped_char">escaped_char</a>     = `\` ( "a" | "b" | "f" | "n" | "r" | "t" | "v" | `\` | "'" | `"` ) .
</pre>

```go
'a'
'ä'
'本'
'\t'
'\000'
'\007'
'\377'
'\x07'
'\xff'
'\u12e4'
'\U00101234'
'\''         // 작은따옴표 문자를 포함하는 룬 리터럴
'aa'         // 허용되지 않음: 문자가 너무 많음
'\k'         // 허용되지 않음: 백슬래시 뒤의 k는 인식되지 않음
'\xa'        // 허용되지 않음: 16진수 숫자가 너무 적음
'\0'         // 허용되지 않음: 8진수 숫자가 너무 적음
'\400'       // 허용되지 않음: 8진수 값이 255를 초과함
'\uDFFF'     // 허용되지 않음: 서로게이트 반쪽
'\U00110000' // 허용되지 않음: 유효하지 않은 유니코드 코드 포인트
```
