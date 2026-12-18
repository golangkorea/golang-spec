# [타입 선언](#type-declarations)

타입 선언은 식별자인 *타입 이름*을 [타입](/Types/)에 바인딩한다. 타입 선언에는 별칭 선언과 타입 정의의 두 가지 형태가 있다.

<pre class="ebnf">
<a id="TypeDecl">TypeDecl</a> = "type" ( <a href="#TypeSpec">TypeSpec</a> | "(" { <a href="#TypeSpec">TypeSpec</a> ";" } ")" ) .
<a id="TypeSpec">TypeSpec</a> = <a href="#AliasDecl">AliasDecl</a> | <a href="#TypeDef">TypeDef</a> .
</pre>

## [별칭 선언](#alias-declarations)

별칭 선언은 식별자를 주어진 타입에 바인딩한다 [[Go 1.9](/Appendix/language_versions.html#go-19)].

<pre class="ebnf">
<a id="AliasDecl">AliasDecl</a> = <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> [ <a href="/Declarations%20and%20scope/type_parameter_declarations.html#TypeParameters">TypeParameters</a> ] "=" <a href="/Types/#Type">Type</a> .
</pre>

식별자의 [범위](/Declarations%20and%20scope/) 내에서 이는 주어진 타입의 *별칭* 역할을 한다.

```go
type (
	nodeList = []*Node  // nodeList와 []*Node는 동일한 타입이다
	Polar    = polar    // Polar와 polar는 동일한 타입을 나타낸다
)
```

별칭 선언이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)를 지정하는 경우 [[Go 1.24](/Appendix/language_versions.html#go-124)], 타입 이름은 *제네릭 별칭(generic alias)*을 나타낸다. 제네릭 별칭은 사용할 때 반드시 [인스턴스화](/Expressions/instantiations.html)되어야 한다.

```go
type set[P comparable] = map[P]bool
```

별칭 선언에서 주어진 타입은 같은 선언에서 선언된 타입 매개변수일 수 없다.

```go
type A[P any] = P   // 허용되지 않음: P는 A의 선언에서 선언된 타입 매개변수이다

func f[P any]() {
	type A = P  // 가능: T는 감싸고 있는 함수에서 선언된 타입 매개변수이다
}
```

## [타입 정의](#type-definitions)

타입 정의는 주어진 타입과 동일한 [기저 타입](/Properties%20of%20types%20and%20values/underlying_types.html)과 연산을 갖는 새롭고 구별되는 타입을 생성하고, 식별자인 *타입 이름*을 이에 바인딩한다.

<pre class="ebnf">
<a id="TypeDef">TypeDef</a> = <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> [ <a href="/Declarations%20and%20scope/type_parameter_declarations.html#TypeParameters">TypeParameters</a> ] <a href="/Types/#Type">Type</a> .
</pre>

이 새로운 타입을 *정의된 타입(defined type)*이라고 한다. 이는 생성에 사용된 원래 타입을 포함하여 다른 모든 타입과 [다르다](/Properties%20of%20types%20and%20values/type_identity.html).

```go
type (
	Point struct{ x, y float64 }  // Point와 struct{ x, y float64 }는 서로 다른 타입이다
	polar Point                   // polar와 Point는 서로 다른 타입을 나타낸다
)

type TreeNode struct {
	left, right *TreeNode
	value any
}

type Block interface {
	BlockSize() int
	Encrypt(src, dst []byte)
	Decrypt(src, dst []byte)
}
```

정의된 타입은 자신과 연관된 [메서드](/Declarations%20and%20scope/method_declarations.html)를 가질 수 있다. 주어진 타입에 바인딩된 메서드는 상속하지 않지만, 인터페이스 타입이나 합성 타입 요소의 [메서드 집합](/Properties%20of%20types%20and%20values/method_sets.html)은 변하지 않고 그대로 유지된다:

```go
// Mutex는 Lock과 Unlock 두 개의 메서드를 갖는 데이터 타입이다.
type Mutex struct         { /* Mutex 필드들 */ }
func (m *Mutex) Lock()    { /* Lock 구현 */ }
func (m *Mutex) Unlock()  { /* Unlock 구현 */ }

// NewMutex는 Mutex와 같은 구성을 갖지만 메서드 집합은 비어 있다.
type NewMutex Mutex

// PtrMutex의 기저 타입인 *Mutex의 메서드 집합은 그대로 유지되지만,
// PtrMutex의 메서드 집합은 비어 있다.
type PtrMutex *Mutex

// *PrintableMutex의 메서드 집합은 임베딩된 필드 Mutex에 바인딩된
// Lock과 Unlock 메서드를 포함한다.
type PrintableMutex struct {
	Mutex
}

// MyBlock은 Block과 같은 메서드 집합을 갖는 인터페이스 타입이다.
type MyBlock Block
```

타입 정의를 사용하여 서로 다른 불리언, 숫자, 또는 문자열 타입을 정의하고 그에 메서드를 연결할 수 있다:

```go
type TimeZone int

const (
	EST TimeZone = -(5 + iota)
	CST
	MST
	PST
)

func (tz TimeZone) String() string {
	return fmt.Sprintf("GMT%+dh", tz)
}
```

타입 정의가 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)를 지정하는 경우, 타입 이름은 *제네릭 타입(generic type)*을 나타낸다. 제네릭 타입은 사용할 때 반드시 [인스턴스화](/Expressions/instantiations.html)되어야 한다.

```go
type List[T any] struct {
	next  *List[T]
	value T
}
```

타입 정의에서 주어진 타입은 타입 매개변수일 수 없다.

```go
type T[P any] P    // 허용되지 않음: P는 타입 매개변수이다

func f[P any]() {
	type L P   // 허용되지 않음: P는 감싸고 있는 함수에서 선언된 타입 매개변수이다
}
```

제네릭 타입 역시 자신과 연관된 [메서드](/Declarations%20and%20scope/method_declarations.html)를 가질 수 있다. 이 경우, 메서드 리시버는 제네릭 타입 정의에 존재하는 것과 같은 개수의 타입 매개변수를 선언해야 한다.

```go
// Len 메서드는 연결 리스트 l의 요소 개수를 반환한다.
func (l *List[T]) Len() int  { … }
```
