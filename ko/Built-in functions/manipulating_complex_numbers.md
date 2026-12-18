# [복소수 다루기](#manipulating-complex-numbers)

세 함수가 복소수를 조립하고 분해한다. 내장 함수 `complex`는 부동 소수점 실수부와 허수부로부터 복소수 값을 생성하고, `real`과 `imag`는 복소수 값에서 실수부와 허수부를 추출한다.

<pre class="grammar">
complex(realPart, imaginaryPart floatT) complexT
real(complexT) floatT
imag(complexT) floatT
</pre>

인자의 타입과 반환값의 타입은 서로 대응한다. `complex`의 경우, 두 인자는 동일한 [부동 소수점 타입](/Types/numeric_types.html)이어야 하며, 반환 타입은 그에 대응하는 부동 소수점 성분으로 구성된 [복소수 타입](/Types/numeric_types.html)이다. 즉, `float32` 인자에 대해서는 `complex64`, `float64` 인자에 대해서는 `complex128`이다. 인자 중 하나가 타입 없는 상수로 평가되면, 먼저 암묵적으로 다른 인자의 타입으로 [변환](/Expressions/conversions.html)된다. 두 인자 모두 타입 없는 상수로 평가된다면, 복소수가 아닌 숫자이거나 허수부가 0이어야 하며, 함수의 반환값은 타입 없는 복소수 상수이다.

`real`과 `imag`의 경우, 인자는 복소수 타입이어야 하며, 반환 타입은 그에 대응하는 부동 소수점 타입이다. 즉, `complex64` 인자에 대해서는 `float32`, `complex128` 인자에 대해서는 `float64`이다. 인자가 타입 없는 상수로 평가되면 숫자여야 하며, 함수의 반환값은 타입 없는 부동 소수점 상수이다.

`real`과 `imag` 함수는 함께 `complex`의 역함수를 이루므로, 복소수 타입 `Z`의 값 `z`에 대해 `z == Z(complex(real(z), imag(z)))`가 성립한다.

이 함수들의 피연산자가 모두 상수이면 반환값도 상수이다.

```go
var a = complex(2, -2)             // complex128
const b = complex(1.0, -1.4)       // 타입 없는 복소수 상수 1 - 1.4i
x := float32(math.Cos(math.Pi/2))  // float32
var c64 = complex(5, -x)           // complex64
var s int = complex(1, 0)          // 타입 없는 복소수 상수 1 + 0i는 int로 변환할 수 있음
_ = complex(1, 2<<s)               // 허용되지 않음: 2는 부동 소수점 타입으로 간주되며 시프트 연산을 할 수 없음
var rl = real(c64)                 // float32
var im = imag(a)                   // float64
const c = imag(b)                  // 타입 없는 상수 -1.4
_ = imag(3 << s)                   // 허용되지 않음: 3은 복소수 타입으로 간주되며 시프트 연산을 할 수 없음
```

타입 매개변수 타입의 인자는 허용되지 않는다.
