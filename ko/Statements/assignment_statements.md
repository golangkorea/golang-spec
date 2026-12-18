# [할당문](#assignment-statements)

*할당(assignment)*은 [변수](/Variables/)에 저장된 현재 값을 [식](/Expressions/)이 지정하는 새 값으로 바꾼다. 할당문은 단일 변수에 단일 값을 할당하거나, 같은 개수의 여러 변수에 여러 값을 할당할 수 있다.

<pre class="ebnf">
<a id="Assignment">Assignment</a> = <a href="/Declarations%20and%20scope/constant_declarations.html#ExpressionList">ExpressionList</a> <a href="#assign_op">assign_op</a> <a href="/Declarations%20and%20scope/constant_declarations.html#ExpressionList">ExpressionList</a> .

<a id="assign_op">assign_op</a>  = [ <a href="/Expressions/operators.html#add_op">add_op</a> | <a href="/Expressions/operators.html#mul_op">mul_op</a> ] "=" .
</pre>

좌변의 각 피연산자는 [주소를 취할 수 있는](/Expressions/address_operators.html) 피연산자, 맵 인덱스 식, 또는 (`=` 할당에 한해) [빈 식별자](/Declarations%20and%20scope/blank_identifier.html)여야 한다. 피연산자는 괄호로 묶을 수 있다.

```go
x = 1
*p = f()
a[i] = 23
(k) = <-ch  // k = <-ch와 같음
```

*op*가 이항 [산술 연산자](/Expressions/arithmetic_operators.html)인 *할당 연산(assignment operation)* `x` *op*`=` `y`는 `x` `=` `x` *op* `(y)`와 동등하지만 `x`를 한 번만 평가한다. *op*`=` 구문은 단일 토큰이다. 할당 연산에서는 좌변과 우변의 식 목록 모두 정확히 하나의 단일 값 식을 포함해야 하며, 좌변 식은 빈 식별자여서는 안 된다.

```go
a[i] <<= 2
i &^= 1<<n
```

튜플 할당(tuple assignment)은 다중 값 연산의 개별 요소를 변수 목록에 할당한다. 여기에는 두 가지 형태가 있다. 첫 번째 형태에서는 우변 피연산자가 함수 호출, [채널](/Types/channel_types.html) 또는 [맵](/Types/map_types.html) 연산, 또는 [타입 단언](/Expressions/type_assertions.html)과 같은 단일 다중 값 식이다. 좌변 피연산자의 개수는 값의 개수와 일치해야 한다. 예를 들어, `f`가 두 개의 값을 반환하는 함수라면,

```go
x, y = f()
```

첫 번째 값을 `x`에 할당하고 두 번째 값을 `y`에 할당한다. 두 번째 형태에서는 좌변 피연산자의 개수가 우변 식의 개수와 같아야 하며, 우변의 각 식은 단일 값이어야 하고, 우변의 *n*번째 식이 좌변의 *n*번째 피연산자에 할당된다:

```go
one, two, three = '一', '二', '三'
```

[빈 식별자](/Declarations%20and%20scope/blank_identifier.html)는 할당에서 우변의 값을 무시하는 방법을 제공한다:

```go
_ = x       // x를 평가하지만 무시한다
x, _ = f()  // f()를 평가하지만 두 번째 반환값을 무시한다
```

할당은 두 단계로 진행된다. 첫째로, 좌변의 [인덱스 식](/Expressions/index_expressions.html) 피연산자 및 ([선택자](/Expressions/selectors.html)의 암묵적 포인터 간접 참조를 포함한) [포인터 간접 참조](/Expressions/address_operators.html) 피연산자와 우변의 식들이 모두 [일반적인 평가 순서](/Expressions/order_of_evaluation.html)에 따라 평가된다. 둘째로, 할당이 왼쪽에서 오른쪽 순서로 수행된다.

```go
a, b = b, a  // a와 b를 교환한다

x := []int{1, 2, 3}
i := 0
i, x[i] = 1, 2  // i = 1, x[0] = 2로 설정한다

i = 0
x[i], i = 2, 1  // x[0] = 2, i = 1로 설정한다

x[0], x[0] = 1, 2  // x[0] = 1로 설정한 다음 x[0] = 2로 설정한다 (따라서 마지막에는 x[0] == 2)

x[1], x[3] = 4, 5  // x[1] = 4로 설정한 다음 x[3] = 5를 설정할 때 패닉한다

type Point struct { x, y int }
var p *Point
x[2], p.x = 6, 7  // x[2] = 6으로 설정한 다음 p.x = 7을 설정할 때 패닉한다

i = 2
x = []int{3, 5, 7}
for i, x[i] = range x {  // i, x[2] = 0, x[0]으로 설정한다
	break
}
// 이 루프 이후 i == 0이고 x는 []int{3, 5, 3}이다
```

할당에서 각 값은 할당 대상 피연산자의 타입에 [할당 가능](/Properties%20of%20types%20and%20values/assignability.html)해야 하며, 다음의 특수한 경우들이 있다:

1. 타입이 있는 모든 값은 빈 식별자에 할당할 수 있다.
2. 타입 없는 상수를 interface 타입의 변수나 빈 식별자에 할당하면, 그 상수는 먼저 암묵적으로 자체의 [기본 타입](/Constants/)으로 [변환](/Expressions/conversions.html)된다.
3. 타입 없는 불리언 값을 interface 타입의 변수나 빈 식별자에 할당하면, 그 값은 먼저 암묵적으로 `bool` 타입으로 변환된다.

변수에 값을 할당할 때, 변수에 저장된 데이터만 교체된다. 값에 [참조](/Properties%20of%20types%20and%20values/representation_of_values.html)가 포함되어 있는 경우, 할당은 참조를 복사할 뿐 참조 대상 데이터(예: 슬라이스의 기저 배열)의 복사본을 만들지 않는다.

```go
var s1 = []int{1, 2, 3}
var s2 = s1                    // s2는 s1의 슬라이스 디스크립터(descriptor)를 저장한다
s1 = s1[:1]                    // s1의 길이는 1이지만 여전히 s2와 기저 배열을 공유한다
s2[0] = 42                     // s2[0]을 설정하면 s1[0]도 함께 변경된다
fmt.Println(s1, s2)            // [42] [42 2 3] 출력

var m1 = make(map[string]int)
var m2 = m1                    // m2는 m1의 맵 디스크립터(descriptor)를 저장한다
m1["foo"] = 42                 // m1["foo"]를 설정하면 m2["foo"]도 함께 변경된다
fmt.Println(m2["foo"])         // 42 출력
```
