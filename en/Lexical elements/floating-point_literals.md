# [Floating-point literals](#floating-point-literals)

A floating-point literal is a decimal or hexadecimal representation of a [floating-point constant](/Constants/).

A decimal floating-point literal consists of an integer part (decimal digits), a decimal point, a fractional part (decimal digits), and an exponent part (`e` or `E` followed by an optional sign and decimal digits). One of the integer part or the fractional part may be elided; one of the decimal point or the exponent part may be elided. An exponent value exp scales the mantissa (integer and fractional part) by 10<sup>exp</sup>.

A hexadecimal floating-point literal consists of a `0x` or `0X` prefix, an integer part (hexadecimal digits), a radix point, a fractional part (hexadecimal digits), and an exponent part (`p` or `P` followed by an optional sign and decimal digits). One of the integer part or the fractional part may be elided; the radix point may be elided as well, but the exponent part is required. (This syntax matches the one given in IEEE 754-2008 §5.12.3.) An exponent value exp scales the mantissa (integer and fractional part) by 2<sup>exp</sup> [[Go 1.13](/Appendix/language_versions.html#go-113)].

For readability, an underscore character `_` may appear after a base prefix or between successive digits; such underscores do not change the literal value.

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
0x15e-2      // == 0x15e - 2 (integer subtraction)

0x.p1        // invalid: mantissa has no digits
1p-2         // invalid: p exponent requires hexadecimal mantissa
0x1.5e-2     // invalid: hexadecimal mantissa requires p exponent
1_.5         // invalid: _ must separate successive digits
1._5         // invalid: _ must separate successive digits
1.5_e1       // invalid: _ must separate successive digits
1.5e_1       // invalid: _ must separate successive digits
1.5e1_       // invalid: _ must separate successive digits
```
