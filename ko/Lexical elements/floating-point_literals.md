# [부동 소수점 리터럴](#floating-point-literals)

부동 소수점 리터럴은 [부동 소수점 상수](/Constants/)의 10진수 또는 16진수 표현이다.

10진수 부동 소수점 리터럴은 정수부(10진수 숫자들), 소수점, 소수부(10진수 숫자들), 그리고 지수부(`e` 또는 `E` 뒤에 선택적 부호와 10진수 숫자들이 따름)로 구성된다. 정수부나 소수부 중 하나는 생략될 수 있으며, 소수점이나 지수부 중 하나도 생략될 수 있다. 지수 값 exp는 가수(mantissa, 정수부와 소수부)에 10<sup>exp</sup>를 곱해 크기를 조정한다.

16진수 부동 소수점 리터럴은 `0x` 또는 `0X` 접두사, 정수부(16진수 숫자들), 기수점(radix point), 소수부(16진수 숫자들), 그리고 지수부(`p` 또는 `P` 뒤에 선택적 부호와 10진수 숫자들이 따름)로 구성된다. 정수부나 소수부 중 하나는 생략될 수 있으며 기수점 역시 생략될 수 있지만, 지수부는 필수이다. (이 문법은 IEEE 754-2008 §5.12.3에 주어진 문법과 일치한다.) 지수 값 exp는 가수(정수부와 소수부)에 2<sup>exp</sup>를 곱해 크기를 조정한다 [[Go 1.13](/Appendix/language_versions.html#go-113)].

가독성을 위해 밑줄 문자 `_`가 진법 접두사 뒤나 연속된 숫자들 사이에 나타날 수 있으며, 이러한 밑줄은 리터럴 값을 바꾸지 않는다.

<pre class="ebnf">
<a id="float_lit">float_lit</a>         = <a href="#decimal_float_lit">decimal_float_lit</a> | <a href="#hex_float_lit">hex_float_lit</a> .

<a id="decimal_float_lit">decimal_float_lit</a> = <a href="/Lexical%20elements/integer_literals.html#decimal_digits">decimal_digits</a> "." [ <a href="/Lexical%20elements/integer_literals.html#decimal_digits">decimal_digits</a> ] [ <a href="#decimal_exponent">decimal_exponent</a> ] |
                    <a href="/Lexical%20elements/integer_literals.html#decimal_digits">decimal_digits</a> <a href="#decimal_exponent">decimal_exponent</a> |
                    "." <a href="/Lexical%20elements/integer_literals.html#decimal_digits">decimal_digits</a> [ <a href="#decimal_exponent">decimal_exponent</a> ] .
<a id="decimal_exponent">decimal_exponent</a>  = ( "e" | "E" ) [ "+" | "-" ] <a href="/Lexical%20elements/integer_literals.html#decimal_digits">decimal_digits</a> .

<a id="hex_float_lit">hex_float_lit</a>     = "0" ( "x" | "X" ) <a href="#hex_mantissa">hex_mantissa</a> <a href="#hex_exponent">hex_exponent</a> .
<a id="hex_mantissa">hex_mantissa</a>      = [ "_" ] <a href="/Lexical%20elements/integer_literals.html#hex_digits">hex_digits</a> "." [ <a href="/Lexical%20elements/integer_literals.html#hex_digits">hex_digits</a> ] |
                    [ "_" ] <a href="/Lexical%20elements/integer_literals.html#hex_digits">hex_digits</a> |
                    "." <a href="/Lexical%20elements/integer_literals.html#hex_digits">hex_digits</a> .
<a id="hex_exponent">hex_exponent</a>      = ( "p" | "P" ) [ "+" | "-" ] <a href="/Lexical%20elements/integer_literals.html#decimal_digits">decimal_digits</a> .
</pre>

```go
0.
72.40
072.40       // == 72.40
2.71828
1.e+0
6.67428e-11
1E6
.25
.12345E+5
1_5.         // == 15.0
0.15e+0_2    // == 15.0

0x1p-2       // == 0.25
0x2.p10      // == 2048.0
0x1.Fp+0     // == 1.9375
0X.8p-0      // == 0.5
0X_1FFFP-16  // == 0.1249847412109375
0x15e-2      // == 0x15e - 2 (정수 뺄셈)

0x.p1        // 유효하지 않음: 가수에 숫자가 없음
1p-2         // 유효하지 않음: p 지수에는 16진수 가수가 필요함
0x1.5e-2     // 유효하지 않음: 16진수 가수에는 p 지수가 필요함
1_.5         // 유효하지 않음: _는 연속된 숫자를 구분해야 함
1._5         // 유효하지 않음: _는 연속된 숫자를 구분해야 함
1.5_e1       // 유효하지 않음: _는 연속된 숫자를 구분해야 함
1.5e_1       // 유효하지 않음: _는 연속된 숫자를 구분해야 함
1.5e1_       // 유효하지 않음: _는 연속된 숫자를 구분해야 함
```
