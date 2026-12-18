# [선택자](#selectors)

[패키지 이름](/Packages/package_clause.html)이 아닌 [기본 식](/Expressions/primary_expressions.html) `x`에 대해, *선택자 식*

```go
x.f
```

은 값 `x`(또는 때때로 `*x`; 아래 참조)의 필드 또는 메서드 `f`를 나타낸다. 식별자 `f`를 (필드 또는 메서드) *선택자*라고 하며, [빈 식별자](/Declarations%20and%20scope/blank_identifier.html)가 아니어야 한다. 선택자 식의 타입은 `f`의 타입이다. `x`가 패키지 이름이면 [한정적 식별자](/Expressions/qualified_identifiers.html) 절을 참조하라.

선택자 `f`는 타입 `T`의 필드나 메서드 `f`를 나타낼 수도 있고, `T`의 중첩된 [임베드된 필드](/Types/struct_types.html)의 필드나 메서드 `f`를 가리킬 수도 있다. `f`에 도달하기 위해 거치는 임베드된 필드의 수를 `T`에서의 *깊이*라고 부른다. `T`에 선언된 필드나 메서드 `f`의 깊이는 0이다. `T` 안의 임베드된 필드 `A`에 선언된 필드나 메서드 `f`의 깊이는 `A` 안에서의 `f`의 깊이 더하기 1이다.

선택자에는 다음 규칙이 적용된다:

1. `T`가 포인터 타입도 아니고 interface 타입도 아닐 때 타입 `T` 또는 `*T`의 값 `x`에 대해, `x.f`는 그러한 `f`가 존재하는 `T` 내 가장 얕은 깊이의 필드나 메서드를 나타낸다. 가장 얕은 깊이에 [단 하나의 `f`](/Declarations%20and%20scope/uniqueness_of_identifiers.html)만 존재하지 않으면 선택자 식은 허용되지 않는다.
2. `I`가 interface 타입일 때 타입 `I`의 값 `x`에 대해, `x.f`는 `x`의 동적 값이 가진 이름이 `f`인 실제 메서드를 나타낸다. `I`의 [메서드 집합](/Properties%20of%20types%20and%20values/method_sets.html)에 이름이 `f`인 메서드가 없으면 선택자 식은 허용되지 않는다.
3. 예외로, `x`의 타입이 [정의된](/Declarations%20and%20scope/type_declarations.html#type-definitions) 포인터 타입이고 `(*x).f`가 (메서드가 아닌) 필드를 나타내는 유효한 선택자 식이라면, `x.f`는 `(*x).f`의 축약형이다.
4. 그 외 모든 경우에 `x.f`는 허용되지 않는다.
5. `x`가 포인터 타입이고 값이 `nil`이며 `x.f`가 구조체 필드를 나타내는 경우, `x.f`에 할당하거나 `x.f`를 평가하면 [런타임 패닉](/Run-time%20panics/)이 발생한다.
6. `x`가 interface 타입이고 값이 `nil`인 경우, 메서드 `x.f`를 [호출하거나](/Expressions/calls.html) [평가하면](/Expressions/method_values.html) [런타임 패닉](/Run-time%20panics/)이 발생한다.

예를 들어, 다음과 같은 선언이 주어졌을 때:

```go
type T0 struct {
	x int
}

func (*T0) M0()

type T1 struct {
	y int
}

func (T1) M1()

type T2 struct {
	z int
	T1
	*T0
}

func (*T2) M2()

type Q *T2

var t T2     // t.T0 != nil인 경우
var p *T2    // p != nil이고 (*p).T0 != nil인 경우
var q Q = p
```

다음과 같이 작성할 수 있으며:

```go
t.z          // t.z
t.y          // t.T1.y
t.x          // (*t.T0).x

p.z          // (*p).z
p.y          // (*p).T1.y
p.x          // (*(*p).T0).x

q.x          // (*(*q).T0).x        (*q).x는 유효한 필드 선택자이다

p.M0()       // ((*p).T0).M0()      M0은 *T0 리시버를 기대한다
p.M1()       // ((*p).T1).M1()      M1은 T1 리시버를 기대한다
p.M2()       // p.M2()              M2는 *T2 리시버를 기대한다
t.M2()       // (&t).M2()           M2는 *T2 리시버를 기대한다, 호출 절 참조
```

다음은 유효하지 않다:

```go
q.M0()       // (*q).M0은 유효하지만 필드 선택자가 아니다
```
