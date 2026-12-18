# [메서드 선언](#method-declarations)

메서드는 *리시버*를 갖는 [함수](/Declarations%20and%20scope/function_declarations.html)이다. 메서드 선언은 식별자인 *메서드 이름*을 메서드에 바인딩하고, 메서드를 리시버의 *기본 타입(base type)*과 연관시킨다.

<pre class="ebnf">
<a id="MethodDecl">MethodDecl</a> = "func" <a href="#Receiver">Receiver</a> <a href="/Types/interface_types.html#MethodName">MethodName</a> [ <a href="/Declarations%20and%20scope/type_parameter_declarations.html#TypeParameters">TypeParameters</a> ] <a href="/Types/function_types.html#Signature">Signature</a> [ <a href="/Declarations%20and%20scope/function_declarations.html#FunctionBody">FunctionBody</a> ] .
<a id="Receiver">Receiver</a>   = <a href="/Types/function_types.html#Parameters">Parameters</a> .
</pre>

리시버는 메서드 이름 앞에 추가 매개변수 절을 통해 지정한다. 이 매개변수 절은 가변 인자가 아닌 단일 매개변수, 즉 리시버만 선언해야 한다. 그 타입은 [정의된](/Declarations%20and%20scope/type_declarations.html#type-definitions) 타입 `T`이거나 정의된 타입 `T`에 대한 포인터여야 하며, 뒤이어 대괄호로 묶인 타입 매개변수 이름 목록 `[P1, P2, …]`이 올 수 있다. `T`를 리시버 *기본 타입*이라고 한다. 리시버 기본 타입은 포인터나 인터페이스 타입일 수 없으며 메서드와 같은 패키지에 선언되어야 한다. 메서드는 리시버 기본 타입에 *바인딩(bound)*되었다고 말하며, 메서드 이름은 타입 `T` 또는 `*T`에 대한 [선택자](/Expressions/selectors.html) 내에서만 볼 수 있다.

[빈 식별자](/Declarations%20and%20scope/blank_identifier.html)가 아닌 리시버 식별자는 메서드 시그니처 내에서 [고유](/Declarations%20and%20scope/uniqueness_of_identifiers.html)해야 한다. 메서드 본문 안에서 리시버의 값이 참조되지 않는다면 선언에서 그 식별자를 생략할 수 있다. 이는 함수와 메서드의 매개변수에도 일반적으로 동일하게 적용된다.

하나의 기본 타입에 바인딩된 메서드들의 빈 식별자가 아닌 이름들은 고유해야 한다. 기본 타입이 [struct 타입](/Types/struct_types.html)인 경우, 빈 식별자가 아닌 메서드 이름과 필드 이름은 서로 달라야 한다.

정의된 타입 `Point`가 주어졌을 때, 다음 선언들은

```go
func (p *Point) Length() float64 {
	return math.Sqrt(p.x * p.x + p.y * p.y)
}

func (p *Point) Scale(factor float64) {
	p.x *= factor
	p.y *= factor
}
```

리시버 타입이 `*Point`인 메서드 `Length`와 `Scale`을 기본 타입 `Point`에 바인딩한다.

리시버 기본 타입이 [제네릭 타입](/Declarations%20and%20scope/type_declarations.html#type-definitions)인 경우, 리시버 명세는 메서드가 사용할 수 있도록 대응하는 타입 매개변수를 선언해야 한다. 이를 통해 메서드에서 리시버 타입 매개변수를 사용할 수 있게 된다. 구문상 이러한 타입 매개변수 선언은 리시버 기본 타입의 [인스턴스화](/Expressions/instantiations.html)처럼 보인다. 즉, 타입 인자는 리시버 기본 타입의 각 타입 매개변수마다 하나씩, 선언되는 타입 매개변수를 나타내는 식별자여야 한다. 타입 매개변수 이름은 리시버 기본 타입 정의에서 대응하는 매개변수 이름과 일치할 필요가 없으며, 빈 식별자가 아닌 모든 매개변수 이름은 리시버 매개변수 절과 메서드 시그니처 내에서 고유해야 한다. 리시버 타입 매개변수의 제약은 리시버 기본 타입 정의에 의해 암묵적으로 정해지며, 대응하는 타입 매개변수는 대응하는 제약을 갖는다.

```go
type Pair[A, B any] struct {
	a A
	b B
}

func (p Pair[A, B]) Swap() Pair[B, A]  { … }  // 리시버가 A, B를 선언한다
func (p Pair[First, _]) First() First  { … }  // 리시버가 Pair의 A에 대응하는 First를 선언한다
```

리시버 타입이 [별칭](/Declarations%20and%20scope/type_declarations.html#alias-declarations)(또는 그에 대한 포인터)으로 표기되는 경우, 해당 별칭은 제네릭이어서는 안 되며, 포인터 간접 참조(indirection) 여부와 무관하게 직접적으로든 다른 별칭을 통해 간접적으로든 인스턴스화된 제네릭 타입을 나타내서는 안 된다.

```go
type GPoint[P any] = Point
type HPoint        = *GPoint[int]
type IPair         = Pair[int, int]

func (*GPoint[P]) Draw(P)   { … }  // 허용되지 않음: 별칭은 제네릭일 수 없다
func (HPoint) Draw(P)       { … }  // 허용되지 않음: 별칭은 인스턴스화된 타입 GPoint[int]를 나타낼 수 없다
func (*IPair) Second() int  { … }  // 허용되지 않음: 별칭은 인스턴스화된 타입 Pair[int, int]를 나타낼 수 없다
```

메서드 선언이 (리시버 명세에 의해 선언된 타입 매개변수에 추가될 수도 있는) [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)를 지정하는 경우, 메서드 이름은 *제네릭 메서드(generic method)*를 나타낸다 [[Go 1.27](/Appendix/language_versions.html#go-127)]. 제네릭 함수와 마찬가지로 제네릭 메서드도 호출되거나 값으로 사용되기 전에 반드시 [인스턴스화](/Expressions/instantiations.html)되어야 한다.

```go
type List[E any] []E

// Apply는 l의 각 요소에 f를 적용하여 얻은 리스트를 반환한다.
func (l List[E]) Apply[F any](f func(E) F) List[F] {
	r := make(List[F], len(l))
	for i, x := range l {
		r[i] = f(x)
	}
	return r
}
```
