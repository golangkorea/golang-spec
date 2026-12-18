# [표현 가능성](#representability)

[상수](/Constants/) `x`는 `T`가 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)가 아닐 때 다음 조건 중 하나에 해당하면 타입 `T`의 값으로 *표현 가능(representable)*하다:

- `x`가 `T`에 의해 [결정되는](/Types/) 값의 집합에 속한다.
- `T`가 [부동 소수점 타입](/Types/numeric_types.html)이고 `x`를 오버플로우 없이 `T`의 정밀도로 반올림할 수 있다. 반올림은 IEEE 754 짝수 반올림(round-to-even) 규칙을 사용하되, IEEE 음의 영(negative zero)은 부호 없는 영(unsigned zero)으로 한 단계 더 단순화된다. 상수 값은 결코 IEEE 음의 영, NaN, 또는 무한대가 되지 않는다.
- `T`가 복소수 타입이고, `x`의 [구성 요소](/Built-in%20functions/manipulating_complex_numbers.html) `real(x)`와 `imag(x)`가 `T`의 구성 요소 타입(`float32` 또는 `float64`)의 값으로 표현 가능하다.

`T`가 타입 매개변수라면, `x`가 `T`의 타입 집합에 속한 각 타입의 값으로 표현 가능할 때 `x`는 타입 `T`의 값으로 표현 가능하다.

```go
x                   T           x를 T의 값으로 표현할 수 있는 이유

'a'                 byte        97은 byte 값의 집합에 속함
97                  rune        rune은 int32의 별칭이며, 97은 32비트 정수 집합에 속함
"foo"               string      "foo"는 string 값의 집합에 속함
1024                int16       1024는 16비트 정수 집합에 속함
42.0                byte        42는 부호 없는 8비트 정수 집합에 속함
1e10                uint64      10000000000은 부호 없는 64비트 정수 집합에 속함
2.718281828459045   float32     2.718281828459045는 float32 값의 집합에 속하는 2.7182817로 반올림됨
-1e-1000            float64     -1e-1000은 IEEE -0.0으로 반올림된 후 0.0으로 더 단순화됨
0i                  int         0은 정수 값임
(42 + 0i)           float32     (허수부가 0인) 42.0은 float32 값의 집합에 속함
```

```go
x                   T           x를 T의 값으로 표현할 수 없는 이유

0                   bool        0은 불리언 값의 집합에 속하지 않음
'a'                 string      'a'는 rune이므로 string 값의 집합에 속하지 않음
1024                byte        1024는 부호 없는 8비트 정수 집합에 속하지 않음
-1                  uint16      -1은 부호 없는 16비트 정수 집합에 속하지 않음
1.1                 int         1.1은 정수 값이 아님
42i                 float32     (0 + 42i)는 float32 값의 집합에 속하지 않음
1e1000              float64     1e1000은 반올림 후 IEEE +Inf로 오버플로우함
```
