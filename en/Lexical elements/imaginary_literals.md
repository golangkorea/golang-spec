# [Imaginary literals](#imaginary-literals)

An imaginary literal represents the imaginary part of a [complex constant](/Constants/). It consists of an [integer](/Lexical%20elements/integer_literals.html) or [floating-point](/Lexical%20elements/floating-point_literals.html) literal followed by the lowercase letter `i`. The value of an imaginary literal is the value of the respective integer or floating-point literal multiplied by the imaginary unit *i* [[Go 1.13](/Appendix/language_versions.html#go-113)]

<pre class="ebnf">
<a id="imaginary_lit">imaginary_lit</a> = (<a href="/Lexical%20elements/integer_literals.html#decimal_digits">decimal_digits</a> | <a href="/Lexical%20elements/integer_literals.html#int_lit">int_lit</a> | <a href="/Lexical%20elements/floating-point_literals.html#float_lit">float_lit</a>) "i" .
</pre>

For backward compatibility, an imaginary literal's integer part consisting entirely of decimal digits (and possibly underscores) is considered a decimal integer, even if it starts with a leading `0`.

```go
0i
0123i         // == 123i for backward-compatibility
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
