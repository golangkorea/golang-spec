# [min과 max](#min-and-max)

내장 함수 `min`과 `max`는 고정된 개수의 [순서 있는 타입](/Expressions/comparison_operators.html) 인자들 중 각각 가장 작은 값 또는 가장 큰 값을 계산한다. 최소한 하나의 인자가 있어야 한다 [[Go 1.21](/Appendix/language_versions.html#go-121)].

[연산자](/Expressions/operators.html)와 동일한 타입 규칙이 적용된다. [순서 있는](/Expressions/comparison_operators.html) 인자 `x`와 `y`에 대해, `x + y`가 유효하면 `min(x, y)`도 유효하며 `min(x, y)`의 타입은 `x + y`의 타입이다(`max`에 대해서도 마찬가지이다). 모든 인자가 상수이면 결과도 상수이다.

```go
var x, y int
m := min(x)                 // m == x
m := min(x, y)              // m은 x와 y 중 더 작은 값
m := max(x, y, 10)          // m은 x와 y 중 더 큰 값이며 최소 10
c := max(1, 2.0, 10)        // c == 10.0 (부동 소수점 종류)
f := max(0, float32(x))     // f의 타입은 float32
var s []string
_ = min(s...)               // 유효하지 않음: 슬라이스 인자는 허용되지 않음
t := max("", "foo", "bar")  // t == "foo" (문자열 종류)
```

숫자 인자의 경우, 모든 NaN이 같다고 가정하면 `min`과 `max`는 교환 법칙과 결합 법칙을 만족한다:

```go
min(x, y)    == min(y, x)
min(x, y, z) == min(min(x, y), z) == min(x, min(y, z))
```

부동 소수점 인자의 음의 0, NaN, 무한대에 대해서는 다음 규칙이 적용된다:

```go
   x        y    min(x, y)    max(x, y)

  -0.0    0.0         -0.0          0.0    // 음의 0은 (음수가 아닌) 0보다 작음
  -Inf      y         -Inf            y    // 음의 무한대는 다른 어떤 수보다도 작음
  +Inf      y            y         +Inf    // 양의 무한대는 다른 어떤 수보다도 큼
   NaN      y          NaN          NaN    // 인자 중 하나라도 NaN이면 결과는 NaN
```

문자열 인자의 경우 `min`의 결과는 바이트 단위 사전순으로 비교했을 때 가장 작은(또는 `max`의 경우 가장 큰) 값을 가진 첫 번째 인자이다:

```go
min(x, y)    == if x <= y then x else y
min(x, y, z) == min(min(x, y), z)
```
