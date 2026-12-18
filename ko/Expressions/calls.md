# [호출](#calls)

[함수 타입](/Types/function_types.html) `F`의 식 `f`가 주어졌을 때,

```go
f(a1, a2, … an)
```

은 인자 `a1, a2, … an`으로 `f`를 호출한다. 하나의 특별한 경우를 제외하고, 인자들은 `F`의 매개변수 타입에 [할당 가능한](/Properties%20of%20types%20and%20values/assignability.html) 단일 값 식이어야 하며 함수가 호출되기 전에 평가된다. 이 식의 타입은 `F`의 결과 타입이다. 메서드 호출도 이와 비슷하지만, 메서드 자체가 해당 메서드의 리시버 타입 값 위의 선택자로 지정된다.

```go
math.Atan2(x, y)  // 함수 호출
var pt *Point
pt.Scale(3.5)     // 리시버 pt를 사용한 메서드 호출
```

`f`가 제네릭 함수를 나타낸다면, 호출되거나 함수 값으로 사용되기 전에 반드시 [인스턴스화](/Expressions/instantiations.html)되어야 한다.

`f`의 타입이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)인 경우, 그 타입 집합에 있는 모든 타입은 동일한 기저 타입을 가져야 하고 그 기저 타입은 함수 타입이어야 하며, 함수 호출은 그 타입에 대해 유효해야 한다.

함수 호출에서, 함수 값과 인자들은 [일반적인 순서](/Expressions/order_of_evaluation.html)로 평가된다. 평가된 후에는 매개변수와 결과를 포함한 함수의 [변수](/Variables/)를 위해 새로운 저장 공간이 할당된다. 그런 다음 호출의 인자들이 함수에 *전달(pass)*되는데, 이는 인자들이 대응하는 함수 매개변수에 [할당](/Statements/assignment_statements.html)됨을 뜻하며, 호출된 함수가 실행을 시작한다. 함수가 반환할 때 함수의 반환 매개변수는 호출자에게 다시 전달된다.

`nil` 함수 값을 호출하면 [런타임 패닉](/Run-time%20panics/)이 발생한다.

특별한 경우로, 함수 또는 메서드 `g`의 반환값들이 다른 함수 또는 메서드 `f`의 매개변수와 개수가 같고 각각 개별적으로 할당 가능하다면, 호출 `f(g(parameters_of_g))`는 `g`의 반환값들을 `f`의 매개변수에 순서대로 전달한 뒤 `f`를 호출한다. `f`의 호출에는 `g`의 호출 외에 다른 인자가 포함되어서는 안 되며, `g`는 최소한 하나의 반환값을 가져야 한다. `f`의 마지막 매개변수가 `...` 매개변수인 경우, 일반 매개변수에 할당된 후 남는 `g`의 반환값들이 그 매개변수에 할당된다.

```go
func Split(s string, pos int) (string, string) {
	return s[0:pos], s[pos:]
}

func Join(s, t string) string {
	return s + t
}

if Join(Split(value, len(value)/2)) != value {
	log.Panic("test fails")
}
```

메서드 호출 `x.m()`은 (`x` 타입의) [메서드 집합](/Properties%20of%20types%20and%20values/method_sets.html)이 `m`을 포함하고 인자 목록이 `m`의 매개변수 목록에 할당될 수 있으면 유효하다. `x`의 [주소를 취할 수 있고](/Expressions/address_operators.html) `&x`의 메서드 집합이 `m`을 포함하면, `x.m()`은 `(&x).m()`의 축약형이다:

```go
var p Point
p.Scale(3.5)
```

별도의 메서드 타입은 없으며 메서드 리터럴도 없다.
