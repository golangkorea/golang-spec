# [비교 연산자](#comparison-operators)

비교 연산자는 두 피연산자를 비교하고 타입 없는 불리언 값을 반환한다.

<pre class="grammar">
==    equal
!=    not equal
&lt;     less
&lt;=    less or equal
&gt;     greater
&gt;=    greater or equal
</pre>

모든 비교에서 첫 번째 피연산자는 두 번째 피연산자의 타입에 [할당 가능](/Properties%20of%20types%20and%20values/assignability.html)해야 하며, 또는 그 반대여야 한다.

동등 연산자 `==`와 `!=`는 *비교 가능(comparable)* 타입의 피연산자에 적용된다. 순서 연산자 `<`, `<=`, `>`, `>=`는 *순서가 있는(ordered)* 타입의 피연산자에 적용된다. 이 용어와 비교 결과는 다음과 같이 정의된다:

- 불리언 타입은 비교 가능하다. 두 불리언 값은 둘 다 `true`이거나 둘 다 `false`이면 같다.
- 정수 타입은 비교 가능하며 순서가 있다. 두 정수 값은 일반적인 방식으로 비교된다.
- 부동 소수점 타입은 비교 가능하며 순서가 있다. 두 부동 소수점 값은 IEEE 754 표준에 정의된 대로 비교된다.
- 복소수 타입은 비교 가능하다. 두 복소수 값 `u`와 `v`는 `real(u) == real(v)`와 `imag(u) == imag(v)`가 모두 참이면 같다.
- string 타입은 비교 가능하며 순서가 있다. 두 문자열 값은 바이트 단위로 사전식으로(lexically byte-wise) 비교된다.
- 포인터 타입은 비교 가능하다. 두 포인터 값은 같은 변수를 가리키거나 둘 다 `nil` 값을 가지면 같다. 서로 다른 [크기가 0인(zero-size)](/System%20considerations/size_and_alignment_guarantees.html) 변수에 대한 포인터는 같을 수도 있고 다를 수도 있다.
- 채널 타입은 비교 가능하다. 두 채널 값은 [`make`](/Built-in%20functions/making_slices,_maps_and_channels.html)에 대한 같은 호출로 생성되었거나 둘 다 `nil` 값을 가지면 같다.
- 타입 매개변수가 아닌 interface 타입은 비교 가능하다. 두 인터페이스 값은 [동일한](/Properties%20of%20types%20and%20values/type_identity.html) 동적 타입과 같은 동적 값을 가지거나 둘 다 `nil` 값을 가지면 같다.
- 인터페이스가 아닌 타입 `X`의 값 `x`와 interface 타입 `T`의 값 `t`는 타입 `X`가 비교 가능하고 `X`가 `T`를 [구현](/Types/interface_types.html#implementing-an-interface)하는 경우 비교할 수 있다. `t`의 동적 타입이 `X`와 동일하고 `t`의 동적 값이 `x`와 같으면 두 값은 같다.
- struct 타입은 모든 필드 타입이 비교 가능할 때 비교 가능하다. 두 struct 값은 대응하는 [빈 식별자](/Declarations%20and%20scope/blank_identifier.html)가 아닌 필드 값이 같으면 같다. 필드는 소스 코드 순서대로 비교되며, 두 필드 값이 다르거나(또는 모든 필드가 비교되면) 즉시 비교가 중단된다.
- 배열 타입은 배열 요소 타입이 비교 가능할 때 비교 가능하다. 두 배열 값은 대응하는 요소 값이 같으면 같다. 요소는 인덱스 오름차순으로 비교되며, 두 요소 값이 다르거나(또는 모든 요소가 비교되면) 즉시 비교가 중단된다.
- 타입 매개변수는 엄격하게 비교 가능할 때(아래 참조) 비교 가능하다.

동일한 동적 타입을 가진 두 인터페이스 값을 비교할 때 해당 타입이 비교 가능하지 않으면 [런타임 패닉](/Run-time%20panics/)이 발생한다. 이 동작은 인터페이스 값을 직접 비교할 때뿐만 아니라 인터페이스 값의 배열이나 인터페이스 타입 필드를 가진 struct를 비교할 때도 적용된다.

슬라이스, map, 함수 타입은 비교 가능하지 않다. 그러나 특별한 경우로 슬라이스, map, 또는 함수 값은 미리 선언된 식별자 `nil`과 비교할 수 있다. 포인터, 채널, 인터페이스 값을 `nil`과 비교하는 것도 허용되며 위의 일반 규칙을 따른다.

```go
const c = 3 < 4            // c는 타입 없는 불리언 상수 true이다

type MyBool bool
var x, y int
var (
	// 비교의 결과는 타입 없는 불리언이다.
	// 일반적인 할당 규칙이 적용된다.
	b3        = x == y // b3는 bool 타입이다
	b4 bool   = x == y // b4는 bool 타입이다
	b5 MyBool = x == y // b5는 MyBool 타입이다
)
```

어떤 타입이 비교 가능하면서 interface 타입이 아니고 interface 타입으로 구성되지도 않은 경우, 그 타입은 *엄격하게 비교 가능(strictly comparable)*하다. 구체적으로:

- 불리언, 숫자, string, 포인터, 채널 타입은 엄격하게 비교 가능하다.
- struct 타입은 모든 필드 타입이 엄격하게 비교 가능할 때 엄격하게 비교 가능하다.
- 배열 타입은 배열 요소 타입이 엄격하게 비교 가능할 때 엄격하게 비교 가능하다.
- 타입 매개변수는 그 타입 집합의 모든 타입이 엄격하게 비교 가능할 때 엄격하게 비교 가능하다.
