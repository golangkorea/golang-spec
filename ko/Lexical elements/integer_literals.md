# [정수 리터럴](#integer-literals)

정수 리터럴은 [정수 상수](/Constants/)를 나타내는 숫자의 시퀀스이다. 선택적인 접두사로 10진수가 아닌 진법을 지정할 수 있다: 2진수는 `0b` 또는 `0B`, 8진수는 `0`, `0o`, 또는 `0O`, 16진수는 `0x` 또는 `0X`이다 [[Go 1.13](/Appendix/language_versions.html#go-113)]. 단일 `0`은 10진수 0으로 간주된다. 16진수 리터럴에서 문자 `a`부터 `f`까지와 `A`부터 `F`까지는 값 10부터 15까지를 나타낸다.

가독성을 위해 밑줄 문자 `_`가 진법 접두사 뒤나 연속된 숫자들 사이에 나타날 수 있으며, 이러한 밑줄은 리터럴의 값을 바꾸지 않는다.

<pre class="ebnf">
<a id="int_lit">int_lit</a>        = <a href="#decimal_lit">decimal_lit</a> | <a href="#binary_lit">binary_lit</a> | <a href="#octal_lit">octal_lit</a> | <a href="#hex_lit">hex_lit</a> .
<a id="decimal_lit">decimal_lit</a>    = "0" | ( "1" … "9" ) [ [ "_" ] <a href="#decimal_digits">decimal_digits</a> ] .
<a id="binary_lit">binary_lit</a>     = "0" ( "b" | "B" ) [ "_" ] <a href="#binary_digits">binary_digits</a> .
<a id="octal_lit">octal_lit</a>      = "0" [ "o" | "O" ] [ "_" ] <a href="#octal_digits">octal_digits</a> .
<a id="hex_lit">hex_lit</a>        = "0" ( "x" | "X" ) [ "_" ] <a href="#hex_digits">hex_digits</a> .

<a id="decimal_digits">decimal_digits</a> = <a href="/Source%20code%20representation/letters_and_digits.html#decimal_digit">decimal_digit</a> { [ "_" ] <a href="/Source%20code%20representation/letters_and_digits.html#decimal_digit">decimal_digit</a> } .
<a id="binary_digits">binary_digits</a>  = <a href="/Source%20code%20representation/letters_and_digits.html#binary_digit">binary_digit</a> { [ "_" ] <a href="/Source%20code%20representation/letters_and_digits.html#binary_digit">binary_digit</a> } .
<a id="octal_digits">octal_digits</a>   = <a href="/Source%20code%20representation/letters_and_digits.html#octal_digit">octal_digit</a> { [ "_" ] <a href="/Source%20code%20representation/letters_and_digits.html#octal_digit">octal_digit</a> } .
<a id="hex_digits">hex_digits</a>     = <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> { [ "_" ] <a href="/Source%20code%20representation/letters_and_digits.html#hex_digit">hex_digit</a> } .
</pre>

```go
42
4_2
0600
0_600
0o600
0O600       // 두 번째 문자는 대문자 'O'
0xBadFace
0xBad_Face
0x_67_7a_2f_cc_40_c6
170141183460469231731687303715884105727
170_141183_460469_231731_687303_715884_105727

_42         // 정수 리터럴이 아니라 식별자
42_         // 유효하지 않음: _는 연속된 숫자를 구분해야 함
4__2        // 유효하지 않음: 한 번에 하나의 _만 허용됨
0_xBadFace  // 유효하지 않음: _는 연속된 숫자를 구분해야 함
```
