# [허수 리터럴](#imaginary-literals)

허수 리터럴은 [복소 상수](/Constants/)의 허수부를 나타낸다. 이는 [정수](/Lexical%20elements/integer_literals.html) 또는 [부동 소수점](/Lexical%20elements/floating-point_literals.html) 리터럴 뒤에 소문자 `i`가 뒤따르는 형태이다. 허수 리터럴의 값은 해당 정수 또는 부동 소수점 리터럴의 값에 허수 단위 *i*를 곱한 값이다 [[Go 1.13](/Appendix/language_versions.html#go-113)]

<pre class="ebnf">
<a id="imaginary_lit">imaginary_lit</a> = (<a href="/Lexical%20elements/integer_literals.html#decimal_digits">decimal_digits</a> | <a href="/Lexical%20elements/integer_literals.html#int_lit">int_lit</a> | <a href="/Lexical%20elements/floating-point_literals.html#float_lit">float_lit</a>) "i" .
</pre>

하위 호환성을 위해, 온전히 10진수 숫자들(및 선택적인 밑줄)로만 구성된 허수 리터럴의 정수부는 맨 앞이 `0`으로 시작하더라도 10진 정수로 간주된다.

```go
0i
0123i         // 하위 호환성을 위해 == 123i
0o123i        // == 0o123 * 1i == 83i
0xabci        // == 0xabc * 1i == 2748i
0.i
2.71828i
1.e+0i
6.67428e-11i
1E6i
.25i
.12345E+5i
0x1p-2i       // == 0x1p-2 * 1i == 0.25i
```
