# [struct 타입](#struct-types)

구조체(struct)는 필드(field)라 불리는 이름 있는 요소들의 나열이며, 각 필드는 이름과 타입을 가진다. 필드 이름은 명시적(IdentifierList)으로 지정하거나 암묵적(EmbeddedField)으로 지정할 수 있다. 구조체 내에서 [빈 식별자](/Declarations%20and%20scope/blank_identifier.html)가 아닌 필드 이름은 반드시 [고유](/Declarations%20and%20scope/uniqueness_of_identifiers.html)해야 한다.

<pre class="ebnf">
<a id="StructType">StructType</a>    = "struct" "{" { <a href="#FieldDecl">FieldDecl</a> ";" } "}" .
<a id="FieldDecl">FieldDecl</a>     = (<a href="/Declarations%20and%20scope/constant_declarations.html#IdentifierList">IdentifierList</a> <a href="/Types/#Type">Type</a> | <a href="#EmbeddedField">EmbeddedField</a>) [ <a href="#Tag">Tag</a> ] .
<a id="EmbeddedField">EmbeddedField</a> = [ "*" ] <a href="/Types/#TypeName">TypeName</a> [ <a href="/Types/#TypeArgs">TypeArgs</a> ] .
<a id="Tag">Tag</a>           = <a href="/Lexical%20elements/string_literals.html#string_lit">string_lit</a> .
</pre>

```go
// 빈 구조체.
struct {}

// 6개의 필드를 가진 구조체.
struct {
	x, y int
	u float32
	_ float32  // 패딩
	A *[]int
	F func()
}
```

명시적인 필드 이름 없이 타입만으로 선언된 필드를 *임베디드 필드(embedded field)*라고 한다. 임베디드 필드는 타입 이름 `T` 또는 인터페이스가 아닌 타입 이름에 대한 포인터 `*T`로 지정되어야 하며, `T` 자체는 포인터 타입이나 타입 매개변수일 수 없다. 한정되지 않은 타입 이름이 필드 이름으로 동작한다.

```go
// 타입 T1, *T2, P.T3, *P.T4의 임베디드 필드 4개를 가진 구조체
struct {
	T1        // 필드 이름은 T1
	*T2       // 필드 이름은 T2
	P.T3      // 필드 이름은 T3
	*P.T4     // 필드 이름은 T4
	x, y int  // 필드 이름은 x와 y
}
```

구조체 타입에서 필드 이름은 고유해야 하므로 다음 선언은 허용되지 않는다:

```go
struct {
	T     // 임베디드 필드 *T 및 *P.T와 충돌
	*T    // 임베디드 필드 T 및 *P.T와 충돌
	*P.T  // 임베디드 필드 T 및 *T와 충돌
}
```

구조체 `x` 내 임베디드 필드의 필드 또는 [메서드](/Declarations%20and%20scope/method_declarations.html) `f`는, `x.f`가 그 필드 또는 메서드 `f`를 가리키는 유효한 [선택자](/Expressions/selectors.html)인 경우 *승격(promoted)*되었다고 한다.

승격된 필드는 구조체의 일반 필드처럼 동작한다.

struct 타입 `S`와 타입 이름 `T`가 주어졌을 때, 승격된 메서드는 다음과 같이 구조체의 메서드 집합에 포함된다:

- `S`가 임베디드 필드 `T`를 포함하면, `S`와 `*S`의 [메서드 집합](/Properties%20of%20types%20and%20values/method_sets.html)은 모두 리시버가 `T`인 승격된 메서드를 포함한다. `*S`의 메서드 집합은 또한 리시버가 `*T`인 승격된 메서드도 포함한다.
- `S`가 임베디드 필드 `*T`를 포함하면, `S`와 `*S`의 메서드 집합은 모두 리시버가 `T` 또는 `*T`인 승격된 메서드를 포함한다.

필드 선언 뒤에는 선택적인 문자열 리터럴 *태그(tag)*가 올 수 있으며, 이는 해당 필드 선언의 모든 필드에 대한 속성이 된다. 빈 태그 문자열은 태그가 없는 것과 동등하다. 태그는 [리플렉션 인터페이스](https://go.dev/pkg/reflect/#StructTag)를 통해 확인할 수 있으며 구조체의 [타입 동일성](/Properties%20of%20types%20and%20values/type_identity.html) 판단에 관여하지만, 그 외에는 무시된다.

```go
struct {
	x, y float64 ""  // 빈 태그 문자열은 태그가 없는 것과 같음
	name string  "any string is permitted as a tag"
	_    [4]byte "ceci n'est pas un champ de structure"
}

// TimeStamp 프로토콜 버퍼에 해당하는 구조체.
// 태그 문자열이 프로토콜 버퍼 필드 번호를 정의한다.
// 이는 reflect 패키지에 설명된 관례를 따른다.
struct {
	microsec  uint64 `protobuf:"1"`
	serverIP6 uint64 `protobuf:"2"`
}
```

struct 타입 `T`는, 포함하는 타입들이 배열이나 구조체 타입으로만 이루어진 경우, 타입 `T`의 필드나 직간접적으로 `T`를 구성 요소로 포함하는 타입의 필드를 포함할 수 없다.

```go
// 유효하지 않은 구조체 타입
type (
	T1 struct{ T1 }            // T1이 T1의 필드를 포함함
	T2 struct{ f [10]T2 }      // T2가 배열의 구성 요소로 T2를 포함함
	T3 struct{ T4 }            // T3가 구조체 T4 내 배열의 구성 요소로 T3를 포함함
	T4 struct{ f [10]T3 }      // T4가 배열 내 구조체 T3의 구성 요소로 T4를 포함함
)

// 유효한 구조체 타입
type (
	T5 struct{ f *T5 }         // T5가 포인터의 구성 요소로 T5를 포함함
	T6 struct{ f func() T6 }   // T6가 함수 타입의 구성 요소로 T6를 포함함
	T7 struct{ f [10][]T7 }    // T7이 배열 내 슬라이스의 구성 요소로 T7을 포함함
)
```
