# [타입 단언](#type-assertions)

[타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)가 아닌 [interface 타입](/Types/interface_types.html)의 식 `x`와 타입 `T`에 대해, 기본 식

```go
x.(T)
```

은 `x`가 `nil`이 아니고 `x`에 저장된 값이 타입 `T`임을 단언한다. `x.(T)` 표기법을 *타입 단언*이라 부른다.

더 정확히 말하면, `T`가 interface 타입이 아닐 때 `x.(T)`는 `x`의 동적 타입이 타입 `T`와 [동일함](/Properties%20of%20types%20and%20values/type_identity.html)을 단언한다. 이 경우 `T`는 `x`의 (interface) 타입을 [구현](/Properties%20of%20types%20and%20values/method_sets.html)해야 하며, 그렇지 않으면 `x`가 타입 `T`의 값을 저장하는 것이 불가능하므로 타입 단언은 유효하지 않다. `T`가 interface 타입이면, `x.(T)`는 `x`의 동적 타입이 인터페이스 `T`를 [구현함](/Types/interface_types.html#implementing-an-interface)을 단언한다.

타입 단언이 성립하면, 식의 값은 `x`에 저장된 값이고 그 타입은 `T`이다. 타입 단언이 거짓이면 [런타임 패닉](/Run-time%20panics/)이 발생한다. 즉, `x`의 동적 타입은 런타임에만 알려지더라도 올바른 프로그램에서 `x.(T)`의 타입은 `T`로 알려져 있다.

```go
var x interface{} = 7          // x의 동적 타입은 int이고 값은 7이다
i := x.(int)                   // i의 타입은 int이고 값은 7이다

type I interface { m() }

func f(y I) {
	s := y.(string)        // 허용되지 않음: string은 I를 구현하지 않는다(메서드 m 누락)
	r := y.(io.Reader)     // r의 타입은 io.Reader이고 y의 동적 타입은 I와 io.Reader를 모두 구현해야 한다
	…
}
```

다음과 같은 특수한 형태의 [할당문](/Statements/assignment_statements.html)이나 초기화에 사용된 타입 단언은

```go
v, ok = x.(T)
v, ok := x.(T)
var v, ok = x.(T)
var v, ok interface{} = x.(T) // v와 ok의 동적 타입은 T와 bool이다
```

추가로 타입 없는 불리언 값을 산출한다. 단언이 성립하면 `ok`의 값은 `true`이다. 그렇지 않으면 `ok`는 `false`이고 `v`의 값은 타입 `T`에 대한 [제로값](/Program%20initialization%20and%20execution/the_zero_value.html)이다. 이 경우 [런타임 패닉](/Run-time%20panics/)은 발생하지 않는다.
