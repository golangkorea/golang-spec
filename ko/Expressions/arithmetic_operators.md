# [산술 연산자](#arithmetic-operators)

산술 연산자는 숫자 값에 적용되며 첫 번째 피연산자와 같은 타입의 결과를 반환한다. 네 가지 표준 산술 연산자(`+`, `-`, `*`, `/`)는 [정수](/Types/numeric_types.html), [부동 소수점](/Types/numeric_types.html), [복소수](/Types/numeric_types.html) 타입에 적용되며, `+`는 [문자열](/Types/string_types.html)에도 적용된다. 비트 논리 연산자와 시프트 연산자는 정수에만 적용된다.

<pre class="grammar">
+    sum                    integers, floats, complex values, strings
-    difference             integers, floats, complex values
*    product                integers, floats, complex values
/    quotient               integers, floats, complex values
%    remainder              integers

&amp;    bitwise AND            integers
|    bitwise OR             integers
^    bitwise XOR            integers
&amp;^   bit clear (AND NOT)    integers

&lt;&lt;   left shift             integer &lt;&lt; integer &gt;= 0
&gt;&gt;   right shift            integer &gt;&gt; integer &gt;= 0
</pre>

피연산자 타입이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)인 경우, 연산자는 해당 타입 집합의 각 타입에 적용 가능해야 한다. 피연산자는 해당 타입 매개변수가 [인스턴스화](/Expressions/instantiations.html)된 타입 인자의 값으로 표현되며, 연산은 그 타입 인자의 정밀도로 계산된다. 예를 들어 다음 함수가 주어졌을 때:

```go
func dotProduct[F ~float32|~float64](v1, v2 []F) F {
	var s F
	for i, x := range v1 {
		y := v2[i]
		s += x * y
	}
	return s
}
```

곱셈 `x * y`와 덧셈 `s += x * y`는 `F`에 대한 타입 인자에 따라 각각 `float32` 또는 `float64` 정밀도로 계산된다.

## [정수 연산자](#integer-operators)

두 정수 값 `x`와 `y`에 대해 정수 몫 `q = x / y`와 나머지 `r = x % y`는 다음 관계를 만족한다:

```go
x = q*y + r  그리고  |r| < |y|
```

이때 `x / y`는 0을 향해 버림된다(["절단 나눗셈(truncated division)"](https://en.wikipedia.org/wiki/Modulo_operation)).

```go
 x     y     x / y     x % y
 5     3       1         2
-5     3      -1        -2
 5    -3      -1         2
-5    -3       1        -2
```

이 규칙의 유일한 예외는 피제수 `x`가 `x`의 정수 타입에서 가장 작은 음수 값일 때, 2의 보수 [정수 오버플로우](#integer-overflow)로 인해 몫 `q = x / -1`이 `x`와 같아진다는 것이다(그리고 `r = 0`).

```go
                         x, q
int8                     -128
int16                  -32768
int32             -2147483648
int64    -9223372036854775808
```

제수가 [상수](/Constants/)인 경우 0이어서는 안 된다. 실행 시점에 제수가 0이면 [런타임 패닉](/Run-time%20panics/)이 발생한다. 피제수가 음수가 아니고 제수가 상수인 2의 거듭제곱이면, 나눗셈은 오른쪽 시프트로 대체될 수 있고 나머지 계산은 비트 AND 연산으로 대체될 수 있다:

```go
 x     x / 4     x % 4     x >> 2     x & 3
 11      2         3         2          3
-11     -2        -3        -3          1
```

시프트 연산자는 왼쪽 피연산자를 오른쪽 피연산자가 지정한 시프트 횟수만큼 시프트하며, 시프트 횟수는 음수가 아니어야 한다. 실행 시점에 시프트 횟수가 음수이면 [런타임 패닉](/Run-time%20panics/)이 발생한다. 시프트 연산자는 왼쪽 피연산자가 부호 있는 정수이면 산술 시프트를, 부호 없는 정수이면 논리 시프트를 수행한다. 시프트 횟수에는 상한이 없다. 시프트 횟수가 `n`일 때 시프트는 왼쪽 피연산자를 1씩 `n`번 시프트한 것처럼 동작한다. 그 결과 `x << 1`은 `x*2`와 같고, `x >> 1`은 `x/2`와 같지만 음의 무한대를 향해 버림된다.

정수 피연산자에 대해 단항 연산자 `+`, `-`, `^`는 다음과 같이 정의된다:

<pre class="grammar">
+x                          is 0 + x
-x    negation              is 0 - x
^x    bitwise complement    is m ^ x  with m = "all bits set to 1" for unsigned x
                                      and  m = -1 for signed x
</pre>

## [정수 오버플로우](#integer-overflow)

[부호 없는 정수](/Types/numeric_types.html) 값에 대해 `+`, `-`, `*`, `<<` 연산은 2<sup>*n*</sup>을 법으로(modulo) 계산되며, 여기서 *n*은 부호 없는 정수 타입의 비트 너비이다. 쉽게 말해 이러한 부호 없는 정수 연산은 오버플로우 시 상위 비트를 버리며, 프로그램은 "래핑(wrap around)"에 의존할 수 있다.

부호 있는 정수의 경우 `+`, `-`, `*`, `/`, `<<` 연산은 허용된 방식으로 오버플로우될 수 있으며, 결괏값이 존재하고 부호 있는 정수 표현, 연산, 피연산자에 의해 결정론적으로 정의된다. 오버플로우는 [런타임 패닉](/Run-time%20panics/)을 일으키지 않는다. 컴파일러는 오버플로우가 발생하지 않는다고 가정하고 코드를 최적화할 수 없다. 예를 들어 `x < x + 1`이 항상 참이라고 가정할 수 없다.

## [부동 소수점 연산자](#floating-point-operators)

부동 소수점 숫자와 복소수에 대해 `+x`는 `x`와 같고, `-x`는 `x`의 음수이다. 부동 소수점 또는 복소수의 0으로 나눈 결과는 IEEE 754 표준을 넘어서 명세되지 않으며, [런타임 패닉](/Run-time%20panics/)의 발생 여부는 구현에 따라 다르다.

구현체는 필요하다면 여러 문장에 걸쳐 여러 부동 소수점 연산을 하나의 융합 연산(fused operation)으로 결합할 수 있으며, 명령어를 개별적으로 실행하고 반올림하여 얻은 값과 다른 결과를 생성할 수 있다. 명시적 [부동 소수점 타입](/Types/numeric_types.html) [변환](/Expressions/conversions.html)은 대상 타입의 정밀도로 반올림하여 그 반올림을 생략하게 되는 융합을 방지한다.

예를 들어 일부 아키텍처는 중간 결과 `x*y`를 반올림하지 않고 `x*y + z`를 계산하는 "융합 곱셈-덧셈"(FMA) 명령어를 제공한다. 다음 예제는 Go 구현체가 이 명령어를 언제 사용할 수 있는지 보여준다:

```go
// r 계산에 FMA가 허용됨: x*y가 명시적으로 반올림되지 않았기 때문
r  = x*y + z
r  = z;   r += x*y
t  = x*y; r = t + z
*p = x*y; r = *p + z
r  = x*y + float64(z)

// r 계산에 FMA가 허용되지 않음: x*y의 반올림이 생략되기 때문
r  = float64(x*y) + z
r  = z; r += float64(x*y)
t  = float64(x*y); r = t + z
```

## [문자열 연결](#string-concatenation)

문자열은 `+` 연산자나 `+=` 할당 연산자를 사용하여 연결할 수 있다:

```go
s := "hi" + string(c)
s += " and good bye"
```

문자열 덧셈은 피연산자를 연결하여 새로운 문자열을 생성한다.
