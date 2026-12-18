# [for 문](#for-statements)

"for" 문은 블록의 반복 실행을 지정한다. 세 가지 형태가 있으며, 반복은 단일 조건, "for" 절, 또는 "range" 절로 제어할 수 있다.

<pre class="ebnf">
<a id="ForStmt">ForStmt</a>   = "for" [ <a href="#Condition">Condition</a> | <a href="#ForClause">ForClause</a> | <a href="#RangeClause">RangeClause</a> ] <a href="/Blocks/#Block">Block</a> .
<a id="Condition">Condition</a> = <a href="/Expressions/operators.html#Expression">Expression</a> .
</pre>

## [단일 조건을 사용하는 for 문](#for-statements-with-single-condition)

가장 단순한 형태에서 "for" 문은 불리언 조건이 참으로 평가되는 동안 블록을 반복 실행하도록 지정한다. 조건은 각 반복 전에 평가된다. 조건이 생략되면 불리언 값 `true`와 같다.

```go
for a < b {
	a *= 2
}
```

## [for 절을 사용하는 for 문](#for-statements-with-for-clause)

ForClause가 있는 "for" 문 역시 조건으로 제어되지만, 추가적으로 할당문이나 증가 또는 감소 문과 같은 *초기화(init)* 문과 *사후(post)* 문을 지정할 수 있다. 초기화 문은 [짧은 변수 선언](/Declarations%20and%20scope/short_variable_declarations.html)일 수 있지만, 사후 문은 그럴 수 없다.

<pre class="ebnf">
<a id="ForClause">ForClause</a> = [ <a href="#InitStmt">InitStmt</a> ] ";" [ <a href="#Condition">Condition</a> ] ";" [ <a href="#PostStmt">PostStmt</a> ] .
<a id="InitStmt">InitStmt</a>  = <a href="/Statements/#SimpleStmt">SimpleStmt</a> .
<a id="PostStmt">PostStmt</a>  = <a href="/Statements/#SimpleStmt">SimpleStmt</a> .
</pre>

```go
for i := 0; i < 10; i++ {
	f(i)
}
```

비어 있지 않다면, 초기화 문은 첫 번째 반복의 조건을 평가하기 전에 한 번 실행된다. 사후 문은 블록이 실행될 때마다 그 뒤에 실행된다(그리고 블록이 실행된 경우에만 실행된다). ForClause의 모든 요소는 비어 있을 수 있으나, 조건만 있는 경우가 아니라면 [세미콜론](/Lexical%20elements/semicolons.html)이 반드시 필요하다. 조건이 생략되면 불리언 값 `true`와 같다.

```go
for cond { S() }    는 다음과 같음    for ; cond ; { S() }
for      { S() }    는 다음과 같음    for true     { S() }
```

각 반복은 자신만의 별도로 선언된 변수(또는 변수들)를 가진다 [[Go 1.22](/Appendix/language_versions.html#go-122)]. 첫 번째 반복에서 사용되는 변수는 초기화 문에 의해 선언된다. 그 이후의 각 반복에서 사용되는 변수는 사후 문을 실행하기 전에 암묵적으로 선언되며, 그 시점의 이전 반복 변수의 값으로 초기화된다.

```go
var prints []func()
for i := 0; i < 5; i++ {
	prints = append(prints, func() { println(i) })
	i++
}
for _, p := range prints {
	p()
}
```

위 코드는 다음을 출력한다.

```go
1
3
5
```

[[Go 1.22](/Appendix/language_versions.html#go-122)] 이전에는 각 반복이 자신만의 별도 변수를 갖는 대신 하나의 변수 집합을 공유한다. 이 경우 위의 예제는 다음을 출력한다.

```go
6
6
6
```

## [range 절을 사용하는 for 문](#for-statements-with-range-clause)

"range" 절이 있는 "for" 문은 배열, 슬라이스, 문자열 또는 맵의 모든 항목, 채널에서 수신한 값, 0부터 상한까지의 정수 값 [[Go 1.22](/Appendix/language_versions.html#go-122)], 또는 이터레이터 함수의 yield 함수에 전달된 값 [[Go 1.23](/Appendix/language_versions.html#go-123)]을 순회한다. 각 항목에 대해 대응하는 *반복 변수*가 존재하면 *반복 값*을 할당한 뒤 블록을 실행한다.

<pre class="ebnf">
<a id="RangeClause">RangeClause</a> = [ <a href="/Declarations%20and%20scope/constant_declarations.html#ExpressionList">ExpressionList</a> "=" | <a href="/Declarations%20and%20scope/constant_declarations.html#IdentifierList">IdentifierList</a> ":=" ] "range" <a href="/Expressions/operators.html#Expression">Expression</a> .
</pre>

"range" 절의 오른쪽에 있는 식을 *범위 식(range expression)*이라 부르며, 이는 배열, 배열을 가리키는 포인터, 슬라이스, 문자열, 맵, [수신 연산](/Expressions/receive_operator.html)을 허용하는 채널, 정수, 또는 특정 시그니처를 가진 함수(아래 참고)일 수 있다. 할당과 마찬가지로, 왼쪽의 피연산자가 존재할 경우 이는 반드시 [주소 지정 가능](/Expressions/address_operators.html)하거나 맵 인덱스 식이어야 하며 반복 변수를 나타낸다. 범위 식이 함수라면 반복 변수의 최대 개수는 함수 시그니처에 따라 달라진다. 범위 식이 채널이거나 정수라면 최대 하나의 반복 변수만 허용되며, 그렇지 않은 경우에는 최대 두 개까지 허용된다. 마지막 반복 변수가 [빈 식별자](/Declarations%20and%20scope/blank_identifier.html)라면, 해당 range 절은 그 식별자가 없는 동일한 절과 같다.

범위 식 `x`는 루프를 시작하기 전에 평가되며, 단 한 가지 예외가 있다. 반복 변수가 최대 하나 존재하고 `x` 또는 [`len(x)`](/Built-in%20functions/length_and_capacity.html)가 [상수](/Constants/)인 경우, 범위 식은 평가되지 않는다.

왼쪽에 있는 함수 호출은 반복마다 한 번씩 평가된다. 각 반복에 대해 해당 반복 변수가 존재할 경우 반복 값은 다음과 같이 생성된다.

<pre class="grammar">
Range expression                                       1st value                2nd value

array or slice      a  [n]E, *[n]E, or []E             index    i  int          a[i]       E
string              s  string type                     index    i  int          see below  rune
map                 m  map[K]V                         key      k  K            m[k]       V
channel             c  chan E, &lt;-chan E                element  e  E
integer value       n  integer type, or untyped int    value    i  see below
function, 0 values  f  func(yield func() bool)
function, 1 value   f  func(yield func(V) bool)        value    v  V                               yield cannot be variadic
function, 2 values  f  func(yield func(K, V) bool)     key      k  K            v          V       yield cannot be variadic
</pre>

1. 배열, 배열을 가리키는 포인터, 또는 슬라이스 값 `a`의 경우, 인덱스 반복 값은 요소 인덱스 0부터 시작하여 증가하는 순서로 생성된다. 반복 변수가 최대 하나 존재하면 range 루프는 0부터 `len(a)-1`까지의 반복 값을 생성하며 배열이나 슬라이스 자체를 인덱싱하지 않는다. `nil` 슬라이스의 경우 반복 횟수는 0이다.
2. 문자열 값의 경우, "range" 절은 바이트 인덱스 0부터 시작하여 문자열 내의 유니코드 코드 포인트를 순회한다. 연속되는 반복에서 인덱스 값은 문자열 내 UTF-8로 인코딩된 연속 코드 포인트의 첫 번째 바이트 인덱스가 되며, `rune` 타입의 두 번째 값은 해당 코드 포인트의 값이 된다. 반복 중 유효하지 않은 UTF-8 시퀀스를 만나면 두 번째 값은 유니코드 대체 문자인 `0xFFFD`가 되고, 다음 반복은 문자열 내에서 단일 바이트만큼 앞으로 이동한다.
3. 맵에 대한 반복 순서는 지정되어 있지 않으며, 한 번의 반복에서 다음 번의 반복으로 갈 때 동일할 것이라 보장되지 않는다. 반복 도중 아직 도달하지 않은 맵 항목이 제거되면 해당 반복 값은 생성되지 않는다. 반복 도중 맵 항목이 새로 생성되면 그 항목은 반복 중에 생성될 수도 있고 건너뛰어질 수도 있다. 이 선택은 생성된 각 항목마다, 그리고 매 반복마다 달라질 수 있다. 맵이 `nil`인 경우 반복 횟수는 0이다.
4. 채널의 경우 생성되는 반복 값은 채널이 [닫힐](/Built-in%20functions/close.html) 때까지 채널을 통해 전송되는 연속적인 값들이다. 채널이 `nil`인 경우 range 식은 영원히 블록된다.
5. 정수 값 `n`이 [정수 타입](/Types/numeric_types.html)이거나 타입 없는 [정수 상수](/Constants/)인 경우, 0부터 `n-1`까지의 반복 값이 증가하는 순서로 생성된다. `n`이 정수 타입이면 반복 값도 동일한 타입을 가진다. 그렇지 않으면 `n`의 타입은 마치 반복 변수에 할당된 것처럼 결정된다. 구체적으로, 반복 변수가 이미 존재하는 경우 반복 값의 타입은 해당 반복 변수의 타입이 되며, 이 변수는 반드시 정수 타입이어야 한다. 반대로 반복 변수가 "range" 절에 의해 선언되거나 생략된 경우 반복 값의 타입은 `n`의 [기본 타입](/Constants/)이 된다. `n` <= 0이면 루프는 어떤 반복도 실행하지 않는다.
6. 함수 `f`의 경우, 새로 합성된 `yield` 함수를 인자로 하여 `f`를 호출함으로써 반복이 진행된다. `f`가 반환되기 전에 `yield`가 호출되면 `yield`에 전달된 인자들이 루프 본문을 한 번 실행하기 위한 반복 값이 된다. 각 연속적인 루프 반복이 끝난 뒤 `yield`는 `true`를 반환하며 루프를 계속하기 위해 다시 호출될 수 있다. 루프 본문이 종료되지 않는 한, "range" 절은 `f`가 반환될 때까지 매 `yield` 호출마다 이러한 방식으로 반복 값을 계속 생성한다. 루프 본문이 (`break` 문 등에 의해) 종료되면 `yield`는 `false`를 반환하며 다시 호출되어서는 안 된다.

범위 식의 타입이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)인 경우, 그 타입 집합 내의 모든 타입은 동일한 기저 타입을 가져야 하고 범위 식이 그 타입에 대해 유효해야 한다. 또는 타입 집합이 채널 타입을 포함한다면 동일한 요소 타입을 가진 채널 타입만 포함해야 하며, 모든 채널 타입이 수신 연산을 허용해야 한다.

반복 변수는 [짧은 변수 선언](/Declarations%20and%20scope/short_variable_declarations.html)(`:=`)의 형태를 사용하여 "range" 절에 의해 선언될 수 있다. 이 경우 변수의 [범위](/Declarations%20and%20scope/)는 "for" 문의 블록이며 각 반복은 자신만의 새로운 변수를 가진다 [[Go 1.22](/Appendix/language_versions.html#go-122)] ([for 절을 사용하는 for 문](#for-statements-with-for-clause)도 참고하라). 변수들은 각 반복 값의 타입을 가진다.

반복 변수가 "range" 절에 의해 명시적으로 선언되지 않은 경우, 해당 변수는 이미 존재해야 한다. 이 경우 반복 값은 [할당문](/Statements/assignment_statements.html)에서와 같이 각각의 변수에 할당된다.

```go
var testdata *struct {
	a *[7]int
}
for i, _ := range testdata.a {
	// testdata.a는 절대 평가되지 않는다; len(testdata.a)는 상수이다
	// i의 범위는 0부터 6까지
	f(i)
}

var a [10]string
for i, s := range a {
	// i의 타입은 int
	// s의 타입은 string
	// s == a[i]
	g(i, s)
}

var key string
var val interface{}  // m의 요소 타입은 val에 할당 가능함
m := map[string]int{"mon":0, "tue":1, "wed":2, "thu":3, "fri":4, "sat":5, "sun":6}
for key, val = range m {
	h(key, val)
}
// key == 반복에서 마지막으로 만난 맵 키
// val == map[key]

var ch chan Work = producer()
for w := range ch {
	doWork(w)
}

// 채널 비우기
for range ch {}

// f(0), f(1), ... f(9) 호출
for i := range 10 {
	// i의 타입은 int (타입 없는 상수 10의 기본 타입)
	f(i)
}

// 허용되지 않음: 256은 uint8에 할당할 수 없음
var u uint8
for u = range 256 {
}

// 허용되지 않음: 1e3은 부동 소수점 상수임
for range 1e3 {
}

// fibo는 피보나치 수열을 생성한다
fibo := func(yield func(x int) bool) {
	f0, f1 := 0, 1
	for yield(f0) {
		f0, f1 = f1, f0+f1
	}
}

// 1000 미만의 피보나치 수 출력:
for x := range fibo {
	if x >= 1000 {
		break
	}
	fmt.Printf("%d ", x)
}
// 출력: 0 1 1 2 3 5 8 13 21 34 55 89 144 233 377 610 987

// 재귀 트리 자료 구조에 대한 반복 지원
type Tree[K cmp.Ordered, V any] struct {
	left, right *Tree[K, V]
	key         K
	value       V
}

func (t *Tree[K, V]) walk(yield func(key K, val V) bool) bool {
	return t == nil || t.left.walk(yield) && yield(t.key, t.value) && t.right.walk(yield)
}

func (t *Tree[K, V]) Walk(yield func(key K, val V) bool) {
	t.walk(yield)
}

// 트리 t를 중위 순회한다
var t Tree[string, int]
for k, v := range t.Walk {
	// k, v 처리
}

// xor는 S의 바이트들을 XOR한 결과를 반환한다
func xor[S ~[]byte](s S) byte {
	var r byte
	for _, b := range s {
		r ^= b
	}
	return r
}
```
