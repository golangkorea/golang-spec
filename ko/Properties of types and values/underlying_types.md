# [기저 타입](#underlying-types)

각 타입 `T`는 *기저 타입(underlying type)*을 가진다: 만약 `T`가 미리 선언된 불리언, 숫자, 또는 string 타입 중 하나이거나 타입 리터럴이라면, 그에 해당하는 기저 타입은 `T` 자기 자신이다. 그렇지 않다면, `T`의 기저 타입은 `T`가 자신의 선언에서 참조하는 타입의 기저 타입이다. 타입 매개변수의 경우 기저 타입은 항상 인터페이스인 [타입 제약](/Declarations%20and%20scope/type_parameter_declarations.html#type-constraints)의 기저 타입이다.

```go
type (
	A1 = string
	A2 = A1
)

type (
	B1 string
	B2 B1
	B3 []B1
	B4 B3
)

func f[P any](x P) { … }
```

`string`, `A1`, `A2`, `B1`, 그리고 `B2`의 기저 타입은 `string`이다. `[]B1`, `B3`, 그리고 `B4`의 기저 타입은 `[]B1`이다. `P`의 기저 타입은 `interface{}`이다.
