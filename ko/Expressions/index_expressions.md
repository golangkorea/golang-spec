# [인덱스 식](#index-expressions)

다음과 같은 형태의 기본 식

```go
a[x]
```

은 `x`로 인덱스된 배열, 배열에 대한 포인터, 슬라이스, 문자열, 또는 맵 `a`의 요소를 나타낸다. 값 `x`는 각각 *인덱스* 또는 *맵 키*라고 부른다. 다음 규칙이 적용된다:

`a`가 맵도 아니고 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)도 아닌 경우:

- 인덱스 `x`는 타입 없는 상수이거나, 그 타입이 [정수](/Types/numeric_types.html) 또는 타입 집합에 정수 타입만 포함하는 타입 매개변수여야 한다
- 상수 인덱스는 음수가 아니어야 하며 `int` 타입의 값으로 [표현 가능](/Properties%20of%20types%20and%20values/representability.html)해야 한다
- 타입 없는 상수 인덱스에는 `int` 타입이 부여된다
- `0 <= x < len(a)`이면 인덱스 `x`는 *범위 안*에 있고, 그렇지 않으면 *범위 밖*에 있다

[배열 타입](/Types/array_types.html) `A`인 `a`에 대해:

- [상수](/Constants/) 인덱스는 범위 안에 있어야 한다
- 런타임에 `x`가 범위 밖에 있으면 [런타임 패닉](/Run-time%20panics/)이 발생한다
- `a[x]`는 인덱스 `x`에 있는 배열 요소이며 `a[x]`의 타입은 `A`의 요소 타입이다

배열 타입에 대한 [포인터](/Types/pointer_types.html) 타입인 `a`에 대해:

- `a[x]`는 `(*a)[x]`의 축약형이다

[슬라이스 타입](/Types/slice_types.html) `S`인 `a`에 대해:

- 런타임에 `x`가 범위 밖에 있으면 [런타임 패닉](/Run-time%20panics/)이 발생한다
- `a[x]`는 인덱스 `x`에 있는 슬라이스 요소이며 `a[x]`의 타입은 `S`의 요소 타입이다

[string 타입](/Types/string_types.html)인 `a`에 대해:

- 문자열 `a`도 상수이면 [상수](/Constants/) 인덱스는 범위 안에 있어야 한다
- 런타임에 `x`가 범위 밖에 있으면 [런타임 패닉](/Run-time%20panics/)이 발생한다
- `a[x]`는 인덱스 `x`에 있는 비상수 바이트 값이며 `a[x]`의 타입은 `byte`이다
- `a[x]`에는 값을 할당할 수 없다

[map 타입](/Types/map_types.html) `M`인 `a`에 대해:

- `x`의 타입은 `M`의 키 타입에 [할당 가능](/Properties%20of%20types%20and%20values/assignability.html)해야 한다
- 맵에 키 `x`를 가진 항목이 있으면, `a[x]`는 키 `x`를 가진 맵 요소이며 `a[x]`의 타입은 `M`의 요소 타입이다
- 맵이 `nil`이거나 그러한 항목이 없으면, `a[x]`는 `M`의 요소 타입에 대한 [제로값](/Program%20initialization%20and%20execution/the_zero_value.html)이다

[타입 매개변수 타입](/Declarations%20and%20scope/type_parameter_declarations.html) `P`인 `a`에 대해:

- 인덱스 식 `a[x]`는 `P`의 타입 집합에 있는 모든 타입의 값에 대해 유효해야 한다.
- `P`의 타입 집합에 있는 모든 타입의 요소 타입은 동일해야 한다. 이 문맥에서 string 타입의 요소 타입은 `byte`이다.
- `P`의 타입 집합에 map 타입이 있는 경우, 그 타입 집합의 모든 타입은 map 타입이어야 하며 각각의 키 타입은 모두 동일해야 한다.
- `a[x]`는 `P`가 인스턴스화된 타입 인자에서 인덱스 `x`에 있는 배열, 슬라이스, 또는 문자열 요소이거나 키 `x`를 가진 맵 요소이며, `a[x]`의 타입은 그 (동일한) 요소 타입들의 타입이다.
- `P`의 타입 집합에 string 타입이 포함되어 있으면 `a[x]`에 값을 할당할 수 없다.

그 외의 경우 `a[x]`는 허용되지 않는다.

타입 `map[K]V`의 맵 `a`에 대한 인덱스 식이 다음과 같은 특수한 형태의 [할당문](/Statements/assignment_statements.html)이나 초기화에 사용되면

```go
v, ok = a[x]
v, ok := a[x]
var v, ok = a[x]
```

추가로 타입 없는 불리언 값을 산출한다. 키 `x`가 맵에 존재하면 `ok`의 값은 `true`이고, 그렇지 않으면 `false`이다.

`nil` 맵의 요소에 값을 할당하면 [런타임 패닉](/Run-time%20panics/)이 발생한다.
