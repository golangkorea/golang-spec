# [배열 타입](#array-types)

배열은 요소 타입(element type)이라 불리는 단일 타입 요소들의 번호가 매겨진 나열이다. 요소의 개수를 배열의 길이라고 하며, 길이는 결코 음수가 될 수 없다.

<pre class="ebnf">
<a id="ArrayType">ArrayType</a>   = "[" <a href="#ArrayLength">ArrayLength</a> "]" <a href="#ElementType">ElementType</a> .
<a id="ArrayLength">ArrayLength</a> = <a href="/Expressions/operators.html#Expression">Expression</a> .
<a id="ElementType">ElementType</a> = <a href="/Types/#Type">Type</a> .
</pre>

길이는 배열 타입의 일부이며, `int` 타입의 값으로 [표현 가능한](/Properties%20of%20types%20and%20values/representability.html) 음이 아닌 [상수](/Constants/)로 평가되어야 한다. 배열 `a`의 길이는 내장 함수 [`len`](/Built-in%20functions/length_and_capacity.html)을 사용하여 알아낼 수 있다. 요소들은 `0`부터 `len(a)-1`까지의 정수 [인덱스](/Expressions/index_expressions.html)로 접근할 수 있다. 배열 타입은 항상 1차원이지만 조합하여 다차원 타입을 구성할 수 있다.

```go
[32]byte
[2*N] struct { x, y int32 }
[1000]*float64
[3][5]int
[2][2][2]float64  // [2]([2]([2]float64))와 같음
```

배열 타입 `T`는, 포함하는 타입들이 배열이나 구조체 타입으로만 이루어진 경우, 타입 `T`의 요소나 직간접적으로 `T`를 구성 요소로 포함하는 타입의 요소를 가질 수 없다.

```go
// 유효하지 않은 배열 타입
type (
	T1 [10]T1                 // T1의 요소 타입이 T1임
	T2 [10]struct{ f T2 }     // T2가 구조체의 구성 요소로 T2를 포함함
	T3 [10]T4                 // T3가 T4 내 구조체의 구성 요소로 T3를 포함함
	T4 struct{ f T3 }         // T4가 구조체 내 배열 T3의 구성 요소로 T4를 포함함
)

// 유효한 배열 타입
type (
	T5 [10]*T5                // T5가 포인터의 구성 요소로 T5를 포함함
	T6 [10]func() T6          // T6가 함수 타입의 구성 요소로 T6를 포함함
	T7 [10]struct{ f []T7 }   // T7이 구조체 내 슬라이스의 구성 요소로 T7을 포함함
)
```
