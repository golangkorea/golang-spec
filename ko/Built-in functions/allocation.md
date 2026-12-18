# [할당](#allocation)

내장 함수 `new`는 새롭게 초기화된 [변수](/Variables/)를 생성하고 그 변수를 가리키는 [포인터](/Types/pointer_types.html)를 반환한다. 이 함수는 단일 인자를 받으며, 인자는 타입이거나 식일 수 있다.

인자가 타입 `T`인 경우, `new(T)`는 [제로값](/Program%20initialization%20and%20execution/the_zero_value.html)으로 초기화된 타입 `T`의 변수를 할당한다.

인자가 식 `x`인 경우, `new(x)`는 `x`의 값으로 초기화된 `x`의 타입의 변수를 할당한다. 그 값이 타입 없는 상수이면 먼저 암묵적으로 [기본 타입](/Constants/)으로 [변환](/Expressions/conversions.html)되며, 타입 없는 불리언 값이면 먼저 암묵적으로 bool 타입으로 변환된다. 미리 선언된 식별자 `nil`은 `new`의 인자로 사용할 수 없다.

예를 들어, `new(int)`와 `new(123)`은 각각 `int` 타입의 새 변수를 가리키는 포인터를 반환한다. 첫 번째 변수의 값은 `0`이고, 두 번째 변수의 값은 `123`이다. 마찬가지로 다음 코드는

```go
type S struct { a int; b float64 }
new(S)
```

`S` 타입의 변수를 할당하고(`a=0`, `b=0.0`으로) 초기화하며, 그 변수의 주소를 담은 `*S` 타입의 값을 반환한다.
