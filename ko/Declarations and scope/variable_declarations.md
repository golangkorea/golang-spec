# [변수 선언](#variable-declarations)

변수 선언은 하나 이상의 [변수](/Variables/)를 생성하고, 각각에 상응하는 식별자를 바인딩하며, 타입과 초기값을 부여한다.

<pre class="ebnf">
<a id="VarDecl">VarDecl</a> = "var" ( <a href="#VarSpec">VarSpec</a> | "(" { <a href="#VarSpec">VarSpec</a> ";" } ")" ) .
<a id="VarSpec">VarSpec</a> = <a href="/Declarations%20and%20scope/constant_declarations.html#IdentifierList">IdentifierList</a> ( <a href="/Types/#Type">Type</a> [ "=" <a href="/Declarations%20and%20scope/constant_declarations.html#ExpressionList">ExpressionList</a> ] | "=" <a href="/Declarations%20and%20scope/constant_declarations.html#ExpressionList">ExpressionList</a> ) .
</pre>

```go
var i int
var U, V, W float64
var k = 0
var x, y float32 = -1, -2
var (
	i       int
	u, v, s = 2.0, 3.0, "bar"
)
var re, im = complexSqrt(-1)
var _, found = entries[name]  // 맵 조회; "found"에만 관심이 있음
```

식 목록이 주어지면 변수는 [할당문](/Statements/assignment_statements.html) 규칙에 따라 해당 식들로 초기화된다. 그렇지 않으면 각 변수는 자신의 [제로값](/Program%20initialization%20and%20execution/the_zero_value.html)으로 초기화된다.

타입이 명시되어 있으면 각 변수에 그 타입이 부여된다. 그렇지 않으면 각 변수에는 할당 시 대응하는 초기값의 타입이 부여된다. 그 값이 타입 없는 상수라면 먼저 암묵적으로 해당 상수의 [기본 타입](/Constants/)으로 [변환](/Expressions/conversions.html)되며, 타입 없는 불리언 값이라면 먼저 암묵적으로 `bool` 타입으로 변환된다. 미리 선언된 식별자 `nil`은 명시적인 타입이 없는 변수를 초기화하는 데 사용할 수 없다.

```go
var d = math.Sin(0.5)  // d는 float64
var i = 42             // i는 int
var t, ok = x.(T)      // t는 T, ok는 bool
var n = nil            // 허용되지 않음
```

구현 제한 사항: 컴파일러는 [함수 본문](/Declarations%20and%20scope/function_declarations.html) 내부에 선언된 변수가 한 번도 사용되지 않는 경우 그 선언을 허용하지 않을 수 있다.
