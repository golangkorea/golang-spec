# [interface 타입](#interface-types)

interface 타입은 *타입 집합(type set)*을 정의한다. interface 타입의 변수는 해당 인터페이스의 타입 집합에 속하는 모든 타입의 값을 저장할 수 있다. 이러한 타입은 [인터페이스를 구현](#implementing-an-interface)한다고 말한다. 초기화되지 않은 interface 타입 변수의 [값](/Properties%20of%20types%20and%20values/representation_of_values.html)은 `nil`이다.

<pre class="ebnf">
<a id="InterfaceType">InterfaceType</a>  = "interface" "{" { <a href="#InterfaceElem">InterfaceElem</a> ";" } "}" .
<a id="InterfaceElem">InterfaceElem</a>  = <a href="#MethodElem">MethodElem</a> | <a href="#TypeElem">TypeElem</a> .
<a id="MethodElem">MethodElem</a>     = <a href="#MethodName">MethodName</a> <a href="/Types/function_types.html#Signature">Signature</a> .
<a id="MethodName">MethodName</a>     = <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> .
<a id="TypeElem">TypeElem</a>       = <a href="#TypeTerm">TypeTerm</a> { "|" <a href="#TypeTerm">TypeTerm</a> } .
<a id="TypeTerm">TypeTerm</a>       = <a href="/Types/#Type">Type</a> | <a href="#UnderlyingType">UnderlyingType</a> .
<a id="UnderlyingType">UnderlyingType</a> = "~" <a href="/Types/#Type">Type</a> .
</pre>

interface 타입은 *인터페이스 요소(interface elements)*의 목록으로 지정된다. 인터페이스 요소는 *메서드*이거나 *타입 요소(type element)*이며, 여기서 타입 요소는 하나 이상의 *타입 항(type terms)*의 합집합이다. 타입 항은 단일 타입이거나 단일 기저 타입이다.

## [기본 인터페이스](#basic-interfaces)

가장 기본적인 형태에서 인터페이스는 (비어 있을 수도 있는) 메서드 목록을 지정한다. 이러한 인터페이스가 정의하는 타입 집합은 해당 메서드를 모두 구현하는 타입들의 집합이며, 이에 대응하는 [메서드 집합](/Properties%20of%20types%20and%20values/method_sets.html)은 정확히 인터페이스에 지정된 메서드들로 이루어진다. 메서드 목록만으로 타입 집합을 완전히 정의할 수 있는 인터페이스를 *기본 인터페이스(basic interfaces)*라고 한다. 인터페이스 메서드는 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)를 선언할 수 없지만, 인터페이스 선언의 타입 매개변수를 사용할 수는 있다.

```go
// 간단한 File 인터페이스.
interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	Close() error
}
```

명시적으로 지정된 각 메서드의 이름은 반드시 [고유](/Declarations%20and%20scope/uniqueness_of_identifiers.html)해야 하며 [빈 식별자](/Declarations%20and%20scope/blank_identifier.html)가 아니어야 한다.

```go
interface {
	String() string
	String() string  // 허용되지 않음: String이 고유하지 않음
	_(x int)         // 허용되지 않음: 메서드는 빈 식별자가 아닌 이름을 가져야 함
}
```

둘 이상의 타입이 하나의 인터페이스를 구현할 수 있다. 예를 들어, 두 타입 `S1`과 `S2`가 다음과 같은 메서드 집합을 가진다면

```go
func (p T) Read(p []byte) (n int, err error)
func (p T) Write(p []byte) (n int, err error)
func (p T) Close() error
```

(여기서 `T`는 `S1` 또는 `S2`를 나타낸다) `S1`과 `S2`가 다른 어떤 메서드를 가지거나 공유하든 상관없이 `File` 인터페이스는 `S1`과 `S2` 모두에 의해 구현된다.

인터페이스의 타입 집합에 속한 모든 타입은 그 인터페이스를 구현한다. 임의의 타입은 여러 개의 서로 다른 인터페이스를 구현할 수 있다. 예를 들어, 모든 타입은 모든 (비인터페이스) 타입의 집합을 나타내는 *빈 인터페이스(empty interface)*를 구현한다:

```go
interface{}
```

편의를 위해, 미리 선언된 타입 `any`는 빈 인터페이스의 별칭이며, 이는 [명명된 타입](/Types/)이 아니다. [[Go 1.18](/Appendix/language_versions.html#go-118)]

마찬가지로, `Locker`라는 인터페이스를 정의하기 위해 [타입 선언](/Declarations%20and%20scope/type_declarations.html) 내에 나타난 다음 인터페이스 명세를 살펴보자:

```go
type Locker interface {
	Lock()
	Unlock()
}
```

만약 `S1`과 `S2`가 다음도 구현한다면

```go
func (p T) Lock() { … }
func (p T) Unlock() { … }
```

이들은 `File` 인터페이스뿐만 아니라 `Locker` 인터페이스도 구현한다.

## [임베디드 인터페이스](#embedded-interfaces)

조금 더 일반적인 형태에서, 인터페이스 `T`는 (한정적일 수 있는) 인터페이스 타입 이름 `E`를 인터페이스 요소로 사용할 수 있다. 이를 `T`에 인터페이스 `E`를 *임베딩(embedding)*한다고 한다 [[Go 1.14](/Appendix/language_versions.html#go-114)]. `T`의 타입 집합은 `T`의 명시적으로 선언된 메서드들이 정의하는 타입 집합과 `T`의 임베디드 인터페이스들의 타입 집합의 *교집합(intersection)*이다. 다시 말해, `T`의 타입 집합은 `T`의 명시적으로 선언된 모든 메서드와 `E`의 모든 메서드를 함께 구현하는 모든 타입의 집합이다 [[Go 1.18](/Appendix/language_versions.html#go-118)].

```go
type Reader interface {
	Read(p []byte) (n int, err error)
	Close() error
}

type Writer interface {
	Write(p []byte) (n int, err error)
	Close() error
}

// ReadWriter의 메서드는 Read, Write, Close이다.
type ReadWriter interface {
	Reader  // ReadWriter의 메서드 집합에 Reader의 메서드를 포함함
	Writer  // ReadWriter의 메서드 집합에 Writer의 메서드를 포함함
}
```

인터페이스를 임베딩할 때, [같은](/Declarations%20and%20scope/uniqueness_of_identifiers.html) 이름을 가진 메서드들은 반드시 [동일한](/Properties%20of%20types%20and%20values/type_identity.html) 시그니처를 가져야 한다.

```go
type ReadCloser interface {
	Reader   // ReadCloser의 메서드 집합에 Reader의 메서드를 포함함
	Close()  // 허용되지 않음: Reader.Close와 Close의 시그니처가 다름
}
```

## [일반 인터페이스](#general-interfaces)

가장 일반적인 형태에서, 인터페이스 요소는 임의의 타입 항 `T`, 기저 타입 `T`를 지정하는 `~T` 형태의 항, 또는 항들의 합집합 `t1|t2|…|tn`이 될 수도 있다 [[Go 1.18](/Appendix/language_versions.html#go-118)]. 메서드 명세와 함께 이러한 요소들을 사용하면 인터페이스의 타입 집합을 다음과 같이 정확하게 정의할 수 있다:

- 빈 인터페이스의 타입 집합은 모든 비인터페이스 타입의 집합이다.
- 비어 있지 않은 인터페이스의 타입 집합은 그 인터페이스 요소들의 타입 집합들의 교집합이다.
- 메서드 명세의 타입 집합은 메서드 집합에 해당 메서드를 포함하는 모든 비인터페이스 타입의 집합이다.
- 비인터페이스 타입 항의 타입 집합은 오직 그 타입 하나만으로 이루어진 집합이다.
- `~T` 형태인 항의 타입 집합은 기저 타입이 `T`인 모든 타입의 집합이다.
- 항들의 *합집합(union)* `t1|t2|…|tn`의 타입 집합은 각 항의 타입 집합들의 합집합이다.

"모든 비인터페이스 타입의 집합"이라는 한정 표현은 현재 프로그램에 선언된 모든 (비인터페이스) 타입만을 가리키는 것이 아니라 모든 가능한 프로그램에 존재할 수 있는 모든 타입을 가리키므로 무한하다. 마찬가지로, 특정 메서드를 구현하는 모든 비인터페이스 타입의 집합이 주어졌을 때, 현재 프로그램의 모든 타입이 그 메서드를 항상 다른 메서드와 짝지어 가지고 있더라도 그 타입들의 메서드 집합의 교집합에는 정확히 그 메서드만 포함된다.

정의상, 인터페이스의 타입 집합에는 인터페이스 타입이 결코 포함되지 않는다.

```go
// 타입 int만을 나타내는 인터페이스.
interface {
	int
}

// 기저 타입이 int인 모든 타입을 나타내는 인터페이스.
interface {
	~int
}

// 기저 타입이 int이고 String 메서드를 구현하는 모든 타입을 나타내는 인터페이스.
interface {
	~int
	String() string
}

// 빈 타입 집합을 나타내는 인터페이스: int이면서 동시에 string인 타입은 존재하지 않음.
interface {
	int
	string
}
```

`~T` 형태의 항에서 `T`의 기저 타입은 반드시 자기 자신이어야 하며, `T`는 인터페이스일 수 없다.

```go
type MyInt int

interface {
	~[]byte  // []byte의 기저 타입은 자기 자신임
	~MyInt   // 허용되지 않음: MyInt의 기저 타입이 MyInt가 아님
	~error   // 허용되지 않음: error는 인터페이스임
}
```

합집합 요소는 타입 집합들의 합집합을 나타낸다:

```go
// Float 인터페이스는 모든 부동 소수점 타입을 나타낸다
// (기저 타입이 float32 또는 float64인 모든 명명된 타입 포함).
type Float interface {
	~float32 | ~float64
}
```

`T` 또는 `~T` 형태의 항에서 타입 `T`는 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)일 수 없으며, 모든 비인터페이스 항들의 타입 집합은 쌍마다 서로소여야 한다(두 타입 집합의 교집합이 공집합이어야 한다). 타입 매개변수 `P`가 주어졌을 때:

```go
interface {
	P                // 허용되지 않음: P는 타입 매개변수임
	int | ~P         // 허용되지 않음: P는 타입 매개변수임
	~int | MyInt     // 허용되지 않음: ~int와 MyInt의 타입 집합이 서로소가 아님 (~int가 MyInt를 포함함)
	float32 | Float  // 타입 집합이 겹치지만 Float는 인터페이스임
}
```

구현 제한: (둘 이상의 항을 가진) 합집합은 [미리 선언된 식별자](/Declarations%20and%20scope/predeclared_identifiers.html) `comparable`이나 메서드를 지정하는 인터페이스를 포함할 수 없으며, `comparable`이나 메서드를 지정하는 인터페이스를 임베딩한 인터페이스도 포함할 수 없다.

[기본 인터페이스](#basic-interfaces)가 아닌 인터페이스는 타입 제약으로만 사용하거나, 제약으로 사용되는 다른 인터페이스의 요소로만 사용할 수 있다. 값이나 변수의 타입, 또는 인터페이스가 아닌 다른 타입의 구성 요소로는 사용할 수 없다.

```go
var x Float                     // 허용되지 않음: Float는 기본 인터페이스가 아님

var x interface{} = Float(nil)  // 허용되지 않음

type Floatish struct {
	f Float                 // 허용되지 않음
}
```

interface 타입 `T`는 직간접적으로 `T` 자신이거나, `T`를 포함하거나, `T`를 임베딩하는 타입 요소를 임베딩할 수 없다.

```go
// 허용되지 않음: Bad는 자기 자신을 임베딩할 수 없음
type Bad interface {
	Bad
}

// 허용되지 않음: Bad1은 Bad2를 통해 자기 자신을 임베딩할 수 없음
type Bad1 interface {
	Bad2
}
type Bad2 interface {
	Bad1
}

// 허용되지 않음: Bad3은 Bad3을 포함하는 합집합을 임베딩할 수 없음
type Bad3 interface {
	~int | ~string | Bad3
}

// 허용되지 않음: Bad4는 요소 타입으로 Bad4를 포함하는 배열을 임베딩할 수 없음
type Bad4 interface {
	[10]Bad4
}
```

## [인터페이스 구현](#implementing-an-interface)

다음 조건 중 하나를 만족하면 타입 `T`는 인터페이스 `I`를 구현한다.

- `T`가 인터페이스가 아니며 `I`의 타입 집합의 원소인 경우, 또는
- `T`가 인터페이스이며 `T`의 타입 집합이 `I`의 타입 집합의 부분집합인 경우.

타입 `T`의 값은 `T`가 인터페이스를 구현할 때 그 인터페이스를 구현한다.
