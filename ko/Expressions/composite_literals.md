# [합성 리터럴](#composite-literals)

합성 리터럴은 평가될 때마다 구조체(struct), 배열, 슬라이스, 맵에 대한 새로운 값을 생성한다. 이는 리터럴의 타입과 그 뒤에 오는 중괄호로 묶인 (비어 있을 수도 있는) 요소 목록으로 구성된다. 각 요소 앞에는 선택적으로 대응하는 키가 올 수 있다.

<pre class="ebnf">
<a id="CompositeLit">CompositeLit</a> = <a href="#LiteralType">LiteralType</a> <a href="#LiteralValue">LiteralValue</a> .
<a id="LiteralType">LiteralType</a>  = <a href="/Types/struct_types.html#StructType">StructType</a> | <a href="/Types/array_types.html#ArrayType">ArrayType</a> | "[" "..." "]" <a href="/Types/array_types.html#ElementType">ElementType</a> |
               <a href="/Types/slice_types.html#SliceType">SliceType</a> | <a href="/Types/map_types.html#MapType">MapType</a> | <a href="/Types/#TypeName">TypeName</a> [ <a href="/Types/#TypeArgs">TypeArgs</a> ] .
<a id="LiteralValue">LiteralValue</a> = "{" [ <a href="#ElementList">ElementList</a> [ "," ] ] "}" .
<a id="ElementList">ElementList</a>  = <a href="#KeyedElement">KeyedElement</a> { "," <a href="#KeyedElement">KeyedElement</a> } .
<a id="KeyedElement">KeyedElement</a> = [ <a href="#Key">Key</a> ":" ] <a href="#Element">Element</a> .
<a id="Key">Key</a>          = <a href="#FieldName">FieldName</a> | <a href="/Expressions/operators.html#Expression">Expression</a> | <a href="#LiteralValue">LiteralValue</a> .
<a id="FieldName">FieldName</a>    = <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> .
<a id="Element">Element</a>      = <a href="/Expressions/operators.html#Expression">Expression</a> | <a href="#LiteralValue">LiteralValue</a> .
</pre>

LiteralType이 타입 매개변수가 아닌 한, 그 [기저 타입](/Properties%20of%20types%20and%20values/underlying_types.html)은 struct, 배열, 슬라이스, 또는 map 타입이어야 한다(타입이 TypeName으로 주어질 때를 제외하고는 문법이 이 제약을 강제한다). LiteralType이 타입 매개변수인 경우, 그 타입 집합에 있는 모든 타입은 동일한 기저 타입을 가져야 하며 그 기저 타입은 유효한 합성 리터럴 타입이어야 한다.

요소와 키의 타입은 LiteralType의 각 필드, 요소, 키 타입에 [할당 가능](/Properties%20of%20types%20and%20values/assignability.html)해야 하며, 추가적인 변환은 없다. 키는 구조체 리터럴에서는 필드 [선택자](/Expressions/selectors.html)로, 배열과 슬라이스 리터럴에서는 인덱스로, 맵 리터럴에서는 키로 해석된다. 동일한 필드 선택자나 상수 키 값으로 여러 요소를 지정하면 에러이다. 리터럴은 요소 목록을 생략할 수 있으며, 그러한 리터럴은 해당 타입의 제로값으로 평가된다.

LiteralType의 TypeName 형태를 사용하는 합성 리터럴이 "if", "for", 또는 "switch" 문의 [키워드](/Lexical%20elements/keywords.html)와 문 블록을 여는 중괄호 사이의 피연산자로 나타나고, 그 합성 리터럴이 소괄호, 대괄호, 또는 중괄호로 둘러싸여 있지 않을 때 파싱 모호성이 발생한다. 이 드문 경우, 리터럴의 여는 중괄호가 문 블록을 시작하는 중괄호로 잘못 파싱된다. 모호성을 해결하려면 합성 리터럴을 소괄호 안에 넣어야 한다.

```go
if x == (T{a,b,c}[i]) { … }
if (x == T{a,b,c}[i]) { … }
```

## [구조체 리터럴](#struct-literals)

키가 없는 구조체 리터럴의 경우, 요소 목록에는 각 구조체 필드가 선언된 순서대로 요소가 하나씩 포함되어야 한다.

키가 있는 구조체 리터럴에는 다음 규칙이 적용된다:

- 모든 요소는 키를 가져야 한다.
- 각 키는 구조체의 (승격된 것일 수도 있는) 필드에 대한 유효한 필드 [선택자](/Expressions/selectors.html) [[Go 1.27](/Appendix/language_versions.html#go-127)]여야 하며, 그 키는 해당 필드를 선택한다.
- 선택된 필드에 도달하기 위해 [거치는](/Expressions/selectors.html) 임베드된 필드(있는 경우)의 타입은 포인터 타입이어서는 안 된다.
- 임베드된 구조체가 다른 키에 의해서도 지정되는 경우, 키는 그 임베드된 구조체 내부의 승격된 필드를 나타내어서는 안 된다.
- 요소 목록이 모든 구조체 필드에 대한 요소를 가질 필요는 없다. 생략된 필드는 해당 필드의 제로값을 갖는다.

다음 선언이 주어졌을 때

```go
type Object  struct { name, color string }
type Point3D struct { Object; x, y, z float64 }
type Line    struct { Object; p, q Point3D }
```

다음과 같이 작성할 수 있으며

```go
origin := Point3D{}                                       // Point3D의 제로값
line1 := Line{Object{}, origin, Point3D{y: -4, z: 12.3}}  // line1.q.x의 제로값
line2 := Line{name: "diagonal", q: Point3D{1, 1, 1}}      // line2.Object.color, line2.p의 제로값
```

필드 선택자는 겹치는 필드를 나타낼 수 없다:

```go
obj   := Object{"edge", "black"}
line3 := Line{Object: obj, name: "diagonal"}              // 유효하지 않음: name은 Object 내부의 필드를 나타낸다
```

## [배열과 슬라이스 리터럴](#array-and-slice-literals)

배열과 슬라이스 리터럴에는 다음 규칙이 적용된다:

- 각 요소는 배열에서 자신의 위치를 표시하는 연관된 정수 인덱스를 가진다.
- 키를 가진 요소는 그 키를 인덱스로 사용한다. 키는 `int` 타입의 값으로 [표현 가능한](/Properties%20of%20types%20and%20values/representability.html) 음수가 아닌 상수여야 하며, 타입이 있는 경우 [정수 타입](/Types/numeric_types.html)이어야 한다.
- 키가 없는 요소는 바로 이전 요소의 인덱스에 1을 더한 값을 사용한다. 첫 번째 요소에 키가 없으면 그 인덱스는 0이다.

합성 리터럴의 [주소를 취하면](/Expressions/address_operators.html) 리터럴의 값으로 초기화된 고유한 [변수](/Variables/)를 가리키는 포인터가 생성된다.

```go
var pointer *Point3D = &Point3D{y: 1000}
```

슬라이스 또는 map 타입의 [제로값](/Program%20initialization%20and%20execution/the_zero_value.html)은 초기화되었지만 비어 있는 같은 타입의 값과 같지 않다는 점에 유의하라. 따라서 빈 슬라이스나 맵 합성 리터럴의 주소를 취하는 것은 [new](/Built-in%20functions/allocation.html)로 새로운 슬라이스나 맵 값을 할당하는 것과 같은 효과를 가지지 않는다.

```go
p1 := &[]int{}    // p1은 값이 []int{}이고 길이가 0인 초기화된 빈 슬라이스를 가리킨다
p2 := new([]int)  // p2는 값이 nil이고 길이가 0인 초기화되지 않은 슬라이스를 가리킨다
```

배열 리터럴의 길이는 리터럴 타입에 지정된 길이이다. 리터럴에 길이보다 적은 수의 요소가 제공되면, 누락된 요소들은 배열 요소 타입의 제로값으로 설정된다. 배열의 인덱스 범위를 벗어나는 인덱스 값을 가진 요소를 제공하면 에러이다. `...` 표기법은 최대 요소 인덱스 더하기 1과 같은 배열 길이를 지정한다.

```go
buffer := [10]string{}             // len(buffer) == 10
intSet := [6]int{1, 2, 3, 5}       // len(intSet) == 6
days := [...]string{"Sat", "Sun"}  // len(days) == 2
```

슬라이스 리터럴은 전체 기저 배열 리터럴을 기술한다. 따라서 슬라이스 리터럴의 길이와 용량은 최대 요소 인덱스 더하기 1이다. 슬라이스 리터럴은 다음과 같은 형태를 가지며

```go
[]T{x1, x2, … xn}
```

배열에 적용된 슬라이스 연산의 축약형이다:

```go
tmp := [n]T{x1, x2, … xn}
tmp[0 : n]
```

## [맵 리터럴](#map-literals)

맵 리터럴의 경우 각 요소는 반드시 키를 가져야 한다. 상수가 아닌 맵 키에 대해서는 [평가 순서](/Expressions/order_of_evaluation.html) 절을 참조하라.

## [요소 타입의 생략](#elision-of-element-types)

배열, 슬라이스, 또는 map 타입 `T`의 합성 리터럴 안에서, 그 자체가 합성 리터럴인 요소나 맵 키는 `T`의 요소 타입이나 키 타입과 동일하다면 해당 리터럴 타입을 생략할 수 있다. 마찬가지로, 합성 리터럴의 주소인 요소나 키는 요소 타입이나 키 타입이 `*T`일 때 `&T`를 생략할 수 있다.

```go
[...]Point{{1.5, -3.5}, {0, 0}}     // [...]Point{Point{1.5, -3.5}, Point{0, 0}}과 같다
[][]int{{1, 2, 3}, {4, 5}}          // [][]int{[]int{1, 2, 3}, []int{4, 5}}과 같다
[][]Point{{{0, 1}, {1, 2}}}         // [][]Point{[]Point{Point{0, 1}, Point{1, 2}}}과 같다
map[string]Point{"orig": {0, 0}}    // map[string]Point{"orig": Point{0, 0}}과 같다
map[Point]string{{0, 0}: "orig"}    // map[Point]string{Point{0, 0}: "orig"}과 같다

type PPoint *Point
[2]*Point{{1.5, -3.5}, {}}          // [2]*Point{&Point{1.5, -3.5}, &Point{}}과 같다
[2]PPoint{{1.5, -3.5}, {}}          // [2]PPoint{PPoint(&Point{1.5, -3.5}), PPoint(&Point{})}과 같다
```

유효한 배열, 슬라이스, 맵 리터럴의 예:

```go
// 소수 목록
primes := []int{2, 3, 5, 7, 9, 2147483647}

// ch가 모음이면 vowels[ch]는 true
vowels := [128]bool{'a': true, 'e': true, 'i': true, 'o': true, 'u': true, 'y': true}

// 배열 [10]float32{-1, 0, 0, 0, -0.1, -0.1, 0, 0, 0, -1}
filter := [10]float32{-1, 4: -0.1, -0.1, 9: -1}

// 평균율 음계(A4 = 440Hz)의 주파수(Hz)
noteFrequency := map[string]float32{
	"C0": 16.35, "D0": 18.35, "E0": 20.60, "F0": 21.83,
	"G0": 24.50, "A0": 27.50, "B0": 30.87,
}
```
