# [길이와 용량](#length-and-capacity)

내장 함수 `len`과 `cap`은 다양한 타입의 인자를 받고 `int` 타입의 결과를 반환한다. 구현체는 결과가 항상 `int`에 들어감을 보장한다.

<pre class="grammar">
Call      Argument type    Result

len(s)    string type      string length in bytes
          [n]T, *[n]T      array length (== n)
          []T              slice length
          map[K]T          map length (number of defined keys)
          chan T           number of elements queued in channel buffer
          type parameter   see below

cap(s)    [n]T, *[n]T      array length (== n)
          []T              slice capacity
          chan T           channel buffer capacity
          type parameter   see below
</pre>

인자 타입이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html) `P`인 경우, 호출 `len(e)`(또는 각각 `cap(e)`)는 `P`의 타입 집합에 속한 각 타입에 대해 유효해야 한다. 결과는 `P`를 [인스턴스화](/Expressions/instantiations.html)할 때 사용된 타입 인자에 해당하는 타입을 가진 인자의 길이(또는 각각 용량)이다.

슬라이스의 용량은 기저 배열에 공간이 할당된 요소의 개수이다. 언제나 다음 관계가 성립한다:

```go
0 <= len(s) <= cap(s)
```

`nil` 슬라이스, map 또는 채널의 길이는 0이다. `nil` 슬라이스 또는 채널의 용량은 0이다.

`s`가 문자열 상수이면 식 `len(s)`는 [상수](/Constants/)이다. `s`의 타입이 배열 또는 배열을 가리키는 포인터이고 식 `s`가 [채널 수신](/Expressions/receive_operator.html)이나 (상수가 아닌) [함수 호출](/Expressions/calls.html)을 포함하지 않는다면 식 `len(s)`와 `cap(s)`는 상수이며, 이 경우 `s`는 평가되지 않는다. 그 외의 경우에는 `len`과 `cap`의 호출은 상수가 아니며 `s`가 평가된다.

```go
const (
	c1 = imag(2i)                    // imag(2i) = 2.0은 상수이다
	c2 = len([10]float64{2})         // [10]float64{2}에는 함수 호출이 포함되어 있지 않다
	c3 = len([10]float64{c1})        // [10]float64{c1}에는 함수 호출이 포함되어 있지 않다
	c4 = len([10]float64{imag(2i)})  // imag(2i)는 상수이므로 함수 호출이 발생하지 않는다
	c5 = len([10]float64{imag(z)})   // 유효하지 않음: imag(z)는 (상수가 아닌) 함수 호출이다
)
var z complex128
```
