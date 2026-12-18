# [할당 가능성](#assignability)

타입 `V`의 값 `x`는 다음 조건 중 하나에 해당하면 타입 `T`의 [변수](/Variables/)에 *할당 가능(assignable)*하다("`x`를 `T`에 할당할 수 있다"):

- `V`와 `T`가 동일하다.
- `V`와 `T`가 동일한 [기저 타입](/Properties%20of%20types%20and%20values/underlying_types.html)을 가지지만 타입 매개변수가 아니고, `V` 또는 `T` 중 적어도 하나가 [명명된 타입(named type)](/Types/)이 아니다.
- `V`와 `T`가 동일한 요소 타입을 가진 채널 타입이고, `V`가 양방향 채널이며, `V` 또는 `T` 중 적어도 하나가 [명명된 타입(named type)](/Types/)이 아니다.
- `T`가 타입 매개변수가 아닌 interface 타입이고, `x`가 `T`를 [구현](/Types/interface_types.html#implementing-an-interface)한다.
- `x`가 (부분적으로 인스턴스화되었을 수도 있는) 제네릭 함수이고, `T`가 함수 타입이며, (완전한 인스턴스화 후) `x`와 `T`가 동일한 기저 타입을 가지도록 `x`에 명시적으로 제공되지 않은 모든 타입 인자를 [추론](/Expressions/type_inference.html)할 수 있다 [[Go 1.27](/Appendix/language_versions.html#go-127)].
- `x`가 미리 선언된 식별자 `nil`이고, `T`가 타입 매개변수가 아닌 포인터, 함수, 슬라이스, map, 채널, 또는 interface 타입이다.
- `x`가 타입 `T`의 값으로 [표현 가능한](/Properties%20of%20types%20and%20values/representability.html) 타입 없는 [상수](/Constants/)이다.

또한 `x`의 타입 `V`나 `T`가 타입 매개변수인 경우, 다음 조건 중 하나에 해당하면 `x`는 타입 `T`의 변수에 할당 가능하다:

- `x`가 미리 선언된 식별자 `nil`이고, `T`가 타입 매개변수이며, `x`가 `T`의 타입 집합에 속한 각 타입에 할당 가능하다.
- `V`가 [명명된 타입(named type)](/Types/)이 아니고, `T`가 타입 매개변수이며, `x`가 `T`의 타입 집합에 속한 각 타입에 할당 가능하다.
- `V`가 타입 매개변수이고 `T`가 명명된 타입이 아니며, `V`의 타입 집합에 속한 각 타입의 값들을 `T`에 할당할 수 있다.
