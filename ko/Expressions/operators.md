# [연산자](#operators)

연산자는 피연산자를 조합하여 식을 구성한다.

<pre class="ebnf">
<a id="Expression">Expression</a> = <a href="#UnaryExpr">UnaryExpr</a> | <a href="#Expression">Expression</a> <a href="#binary_op">binary_op</a> <a href="#Expression">Expression</a> .
<a id="UnaryExpr">UnaryExpr</a>  = <a href="/Expressions/primary_expressions.html#PrimaryExpr">PrimaryExpr</a> | <a href="#unary_op">unary_op</a> <a href="#UnaryExpr">UnaryExpr</a> .

<a id="binary_op">binary_op</a>  = "||" | "&amp;&amp;" | <a href="#rel_op">rel_op</a> | <a href="#add_op">add_op</a> | <a href="#mul_op">mul_op</a> .
<a id="rel_op">rel_op</a>     = "==" | "!=" | "&lt;" | "&lt;=" | ">" | ">=" .
<a id="add_op">add_op</a>     = "+" | "-" | "|" | "^" .
<a id="mul_op">mul_op</a>     = "*" | "/" | "%" | "&lt;&lt;" | "&gt;&gt;" | "&amp;" | "&amp;^" .

<a id="unary_op">unary_op</a>   = "+" | "-" | "!" | "^" | "*" | "&amp;" | "&lt;-" .
</pre>

비교 연산은 [다른 절](/Expressions/comparison_operators.html)에서 다룬다. 그 외의 이항 연산자는 시프트 연산이나 타입 없는 [상수](/Constants/)가 관여하지 않는 한 피연산자의 타입이 [동일해야](/Properties%20of%20types%20and%20values/type_identity.html) 한다. 상수만 관여하는 연산은 [상수 식](/Expressions/constant_expressions.html) 절을 참조한다.

시프트 연산을 제외하면, 한 피연산자가 타입 없는 [상수](/Constants/)이고 다른 피연산자가 그렇지 않을 때 그 상수는 다른 피연산자의 타입으로 암묵적으로 [변환](/Expressions/conversions.html)된다.

시프트 식의 오른쪽 피연산자는 [정수 타입](/Types/numeric_types.html) [[Go 1.13](/Appendix/language_versions.html#go-113)]을 갖거나 `uint` 타입의 값으로 [표현 가능한](/Properties%20of%20types%20and%20values/representability.html) 타입 없는 상수여야 한다. 비상수 시프트 식의 왼쪽 피연산자가 타입 없는 상수이면, 먼저 시프트 식을 왼쪽 피연산자 단독으로 대체했을 때 취하게 될 타입으로 암묵적으로 변환된다.

```go
var a [1024]byte
var s uint = 33

// 다음 예제의 결과는 64비트 int 기준이다.
var i = 1<<s                   // 1은 int 타입이다
var j int32 = 1<<s             // 1은 int32 타입이다; j == 0
var k = uint64(1<<s)           // 1은 uint64 타입이다; k == 1<<33
var m int = 1.0<<s             // 1.0은 int 타입이다; m == 1<<33
var n = 1.0<<s == j            // 1.0은 int32 타입이다; n == true
var o = 1<<s == 2<<s           // 1과 2는 int 타입이다; o == false
var p = 1<<s == 1<<33          // 1은 int 타입이다; p == true
var u = 1.0<<s                 // 허용되지 않음: 1.0은 float64 타입이며 시프트할 수 없다
var u1 = 1.0<<s != 0           // 허용되지 않음: 1.0은 float64 타입이며 시프트할 수 없다
var u2 = 1<<s != 1.0           // 허용되지 않음: 1은 float64 타입이며 시프트할 수 없다
var v1 float32 = 1<<s          // 허용되지 않음: 1은 float32 타입이며 시프트할 수 없다
var v2 = string(1<<s)          // 허용되지 않음: 1은 string으로 변환되며 시프트할 수 없다
var w int64 = 1.0<<33          // 1.0<<33은 상수 시프트 식이다; w == 1<<33
var x = a[1.0<<s]              // 패닉: 1.0은 int 타입이지만 1<<33이 배열 범위를 초과한다
var b = make([]byte, 1.0<<s)   // 1.0은 int 타입이다; len(b) == 1<<33

// 다음 예제의 결과는 32비트 int 기준이며,
// 이는 시프트가 오버플로우됨을 의미한다.
var mm int = 1.0<<s            // 1.0은 int 타입이다; mm == 0
var oo = 1<<s == 2<<s          // 1과 2는 int 타입이다; oo == true
var pp = 1<<s == 1<<33         // 허용되지 않음: 1은 int 타입이지만 1<<33이 int를 오버플로우한다
var xx = a[1.0<<s]             // 1.0은 int 타입이다; xx == a[0]
var bb = make([]byte, 1.0<<s)  // 1.0은 int 타입이다; len(bb) == 0
```

## [연산자 우선순위](#operator-precedence)

단항 연산자는 가장 높은 우선순위를 갖는다. `++`와 `--` 연산자는 식이 아니라 문을 형성하므로 연산자 계층 구조에서 제외된다. 그 결과 `*p++` 문은 `(*p)++`와 같다.

이항 연산자에는 다섯 가지 우선순위 단계가 있다. 곱셈 연산자가 가장 강하게 결합하며, 그다음으로 덧셈 연산자, 비교 연산자, `&&`(논리 AND), 마지막으로 `||`(논리 OR) 순이다:

<pre class="grammar">
Precedence    Operator
    5             *  /  %  &lt;&lt;  &gt;&gt;  &amp;  &amp;^
    4             +  -  |  ^
    3             ==  !=  &lt;  &lt;=  &gt;  &gt;=
    2             &amp;&amp;
    1             ||
</pre>

같은 우선순위의 이항 연산자는 왼쪽에서 오른쪽으로 결합한다. 예를 들어 `x / y * z`는 `(x / y) * z`와 같다.

```go
+x                         // x
42 + a - b                 // (42 + a) - b
23 + 3*x[i]                // 23 + (3 * x[i])
x <= f()                   // x <= f()
^a >> b                    // (^a) >> b
f() || g()                 // f() || g()
x == y+1 && <-chanInt > 0  // (x == (y+1)) && ((<-chanInt) > 0)
```
