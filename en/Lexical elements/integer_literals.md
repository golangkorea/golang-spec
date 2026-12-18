# [Integer literals](#integer-literals)

An integer literal is a sequence of digits representing an [integer constant](/Constants/). An optional prefix sets a non-decimal base: `0b` or `0B` for binary, `0`, `0o`, or `0O` for octal, and `0x` or `0X` for hexadecimal [[Go 1.13](/Appendix/language_versions.html#go-113)]. A single `0` is considered a decimal zero. In hexadecimal literals, letters `a` through `f` and `A` through `F` represent values 10 through 15.

For readability, an underscore character `_` may appear after a base prefix or between successive digits; such underscores do not change the literal's value.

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
0O600       // second character is capital letter 'O'
0xBadFace
0xBad_Face
0x_67_7a_2f_cc_40_c6
170141183460469231731687303715884105727
170_141183_460469_231731_687303_715884_105727

_42         // an identifier, not an integer literal
42_         // invalid: _ must separate successive digits
4__2        // invalid: only one _ at a time
0_xBadFace  // invalid: _ must separate successive digits
```
