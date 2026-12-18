# [타입 매개변수 선언](#type-parameter-declarations)

타입 매개변수 목록은 제네릭 함수, 제네릭 메서드, 또는 제네릭 타입 선언의 *타입 매개변수*를 선언한다. 타입 매개변수 목록은 모든 타입 매개변수 이름이 반드시 존재해야 하고 소괄호 대신 대괄호로 둘러싸인다는 점을 제외하면 일반 [함수 매개변수 목록](/Types/function_types.html)과 비슷하게 생겼다 [[Go 1.18](/Appendix/language_versions.html#go-118), [Go 1.27](/Appendix/language_versions.html#go-127)].

<pre class="ebnf">
<a id="TypeParameters">TypeParameters</a> = "[" <a href="#TypeParamList">TypeParamList</a> [ "," ] "]" .
<a id="TypeParamList">TypeParamList</a>  = <a href="#TypeParamDecl">TypeParamDecl</a> { "," <a href="#TypeParamDecl">TypeParamDecl</a> } .
<a id="TypeParamDecl">TypeParamDecl</a>  = <a href="/Declarations%20and%20scope/constant_declarations.html#IdentifierList">IdentifierList</a> <a href="#TypeConstraint">TypeConstraint</a> .
</pre>

목록에서 빈 식별자가 아닌 모든 이름은 고유해야 한다. 각 이름은 선언 내에서 (아직) 알려지지 않은 타입을 대신하는 플레이스홀더 역할을 하는 새롭고 구별되는 [명명된 타입(named type)](/Types/)인 타입 매개변수를 선언한다. 제네릭 함수, 메서드, 또는 타입이 [인스턴스화](/Expressions/instantiations.html)될 때 타입 매개변수는 *타입 인자*로 치환된다.

```go
[P any]
[S interface{ ~[]byte|string }]
[S ~[]E, E any]
[P Constraint[int]]
[_ any]
```

일반 함수 매개변수마다 매개변수 타입이 있듯이, 각 타입 매개변수에도 그에 대응하는 (메타) 타입이 있으며 이를 [*타입 제약*](#type-constraints)이라고 한다.

제네릭 타입의 타입 매개변수 목록이 제약 `C`를 갖는 단일 타입 매개변수 `P`를 선언할 때, 텍스트 `P C`가 유효한 식을 형성하면 파싱 모호성이 발생한다:

```go
type T[P *C] …
type T[P (C)] …
type T[P *C|Q] …
…
```

이러한 드문 경우에서는 타입 매개변수 목록을 식과 구별할 수 없어 타입 선언이 배열 타입 선언으로 파싱된다. 이 모호성을 해결하려면 제약을 [인터페이스](/Types/interface_types.html)에 임베딩하거나 뒤에 쉼표를 붙인다:

```go
type T[P interface{*C}] …
type T[P *C,] …
```

타입 매개변수는 제네릭 타입과 연관된 [메서드 선언](/Declarations%20and%20scope/method_declarations.html)의 리시버 명세에 의해 선언될 수도 있다.

## [타입 제약](#type-constraints)

*타입 제약*은 해당 타입 매개변수에 허용되는 타입 인자의 집합을 정의하고 그 타입 매개변수 타입의 값이 지원하는 연산을 제어하는 [인터페이스](/Types/interface_types.html)이다 [[Go 1.18](/Appendix/language_versions.html#go-118)].

<pre class="ebnf">
<a id="TypeConstraint">TypeConstraint</a> = <a href="/Types/interface_types.html#TypeElem">TypeElem</a> .
</pre>

제약이 `interface{E}` 형태의 인터페이스 리터럴이고 여기서 `E`가 (메서드가 아닌) 임베딩된 [타입 요소](/Types/interface_types.html)인 경우, 타입 매개변수 목록에서는 편의를 위해 감싸고 있는 `interface{ … }`를 생략할 수 있다:

```go
[T []P]                      // = [T interface{[]P}]
[T ~int]                     // = [T interface{~int}]
[T int|string]               // = [T interface{int|string}]
type Constraint ~int         // 허용되지 않음: ~int는 타입 매개변수 목록 안에 있지 않다
```

[미리 선언된](/Declarations%20and%20scope/predeclared_identifiers.html) [interface 타입](/Types/interface_types.html) `comparable`은 [엄격히 비교 가능한(strictly comparable)](/Expressions/comparison_operators.html) 모든 비인터페이스 타입의 집합을 나타낸다 [[Go 1.18](/Appendix/language_versions.html#go-118)].

타입 매개변수가 아닌 인터페이스는 [비교 가능](/Expressions/comparison_operators.html)하지만 엄격히 비교 가능하지는 않으므로 `comparable`을 구현하지 않는다. 그러나 이들은 `comparable`을 [만족(satisfy)](#satisfying-a-type-constraint)한다.

```go
int                          // comparable 구현함 (int는 엄격히 비교 가능함)
[]byte                       // comparable 구현하지 않음 (슬라이스는 비교할 수 없음)
interface{}                  // comparable 구현하지 않음 (위 내용 참조)
interface{ ~int | ~string }  // 타입 매개변수 전용: comparable 구현함 (int, string 타입은 엄격히 비교 가능함)
interface{ comparable }      // 타입 매개변수 전용: comparable 구현함 (comparable은 자기 자신을 구현함)
interface{ ~int | ~[]byte }  // 타입 매개변수 전용: comparable 구현하지 않음 (슬라이스는 비교할 수 없음)
interface{ ~struct{ any } }  // 타입 매개변수 전용: comparable 구현하지 않음 (any 필드는 엄격히 비교 가능하지 않음)
```

`comparable` 인터페이스와 (`comparable`을 직접 또는 간접적으로 임베딩하는) 인터페이스는 타입 제약으로만 사용할 수 있다. 이들은 값이나 변수의 타입이거나, 다른 비인터페이스 타입의 구성 요소가 될 수 없다.

## [타입 제약 만족](#satisfying-a-type-constraint)

타입 인자 `T`가 `C`에 의해 정의된 타입 집합의 요소인 경우, 즉 `T`가 `C`를 [구현](/Types/interface_types.html#implementing-an-interface)하는 경우, `T`는 타입 제약 `C`를 *만족한다(satisfies)*. 예외적으로, [엄격히 비교 가능한](/Expressions/comparison_operators.html) 타입 제약은 (반드시 엄격히 비교 가능하지 않더라도) [비교 가능한](/Expressions/comparison_operators.html) 타입 인자에 의해서도 만족될 수 있다 [[Go 1.20](/Appendix/language_versions.html#go-120)]. 더 정확히 말하면:

다음 중 하나에 해당하면 타입 `T`는 제약 `C`를 *만족한다*:

- `T`가 `C`를 [구현](/Types/interface_types.html#implementing-an-interface)하거나;
- `C`를 `interface{ comparable; E }` 형태로 쓸 수 있고, 여기서 `E`가 [기본 인터페이스](/Types/interface_types.html#basic-interfaces)이며 `T`가 [비교 가능](/Expressions/comparison_operators.html)하고 `E`를 구현하는 경우이다.

```go
타입 인자          타입 제약                      // 제약 만족 여부

int                interface{ ~int }              // 만족: int는 interface{ ~int }를 구현함
string             comparable                     // 만족: string은 comparable을 구현함 (string은 엄격히 비교 가능함)
[]byte             comparable                     // 만족하지 않음: 슬라이스는 비교할 수 없음
any                interface{ comparable; int }   // 만족하지 않음: any는 interface{ int }를 구현하지 않음
any                comparable                     // 만족: any는 비교 가능하며 기본 인터페이스 any를 구현함
struct{f any}      comparable                     // 만족: struct{f any}는 비교 가능하며 기본 인터페이스 any를 구현함
any                interface{ comparable; m() }   // 만족하지 않음: any는 기본 인터페이스 interface{ m() }을 구현하지 않음
interface{ m() }   interface{ comparable; m() }   // 만족: interface{ m() }은 비교 가능하며 기본 인터페이스 interface{ m() }을 구현함
```

제약 만족 규칙의 이러한 예외 때문에, 타입 매개변수 타입의 피연산자를 비교하면 (comparable 타입 매개변수는 항상 엄격히 비교 가능함에도 불구하고) 런타임에 패닉이 발생할 수 있다.
