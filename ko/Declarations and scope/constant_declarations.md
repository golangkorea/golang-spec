# [상수 선언](#constant-declarations)

상수 선언은 식별자 목록(상수의 이름들)을 [상수 식](/Expressions/constant_expressions.html) 목록의 값들에 바인딩한다. 식별자의 개수는 식의 개수와 같아야 하며, 왼쪽의 *n*번째 식별자는 오른쪽의 *n*번째 식의 값에 바인딩된다.

<pre class="ebnf">
<a id="ConstDecl">ConstDecl</a>      = "const" ( <a href="#ConstSpec">ConstSpec</a> | "(" { <a href="#ConstSpec">ConstSpec</a> ";" } ")" ) .
<a id="ConstSpec">ConstSpec</a>      = <a href="#IdentifierList">IdentifierList</a> [ [ <a href="/Types/#Type">Type</a> ] "=" <a href="#ExpressionList">ExpressionList</a> ] .

<a id="IdentifierList">IdentifierList</a> = <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> { "," <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> } .
<a id="ExpressionList">ExpressionList</a> = <a href="/Expressions/operators.html#Expression">Expression</a> { "," <a href="/Expressions/operators.html#Expression">Expression</a> } .
</pre>

타입이 명시되어 있으면 모든 상수는 지정된 타입을 가지며, 식은 해당 타입에 [할당 가능](/Properties%20of%20types%20and%20values/assignability.html)해야 하고 그 타입은 타입 매개변수여서는 안 된다. 타입이 생략되면 상수들은 각각 대응하는 식의 타입을 갖는다. 식의 값이 타입 없는 [상수](/Constants/)라면 선언된 상수도 타입 없는 상태로 남으며, 상수 식별자는 해당 상수 값을 나타낸다. 예를 들어 식이 부동 소수점 리터럴인 경우, 리터럴의 소수 부분이 0이더라도 상수 식별자는 부동 소수점 상수를 나타낸다.

```go
const Pi float64 = 3.14159265358979323846
const zero = 0.0         // 타입 없는 부동 소수점 상수
const (
	size int64 = 1024
	eof        = -1  // 타입 없는 정수 상수
)
const a, b, c = 3, 4, "foo"  // a = 3, b = 4, c = "foo", 타입 없는 정수 및 문자열 상수
const u, v float32 = 0, 3    // u = 0.0, v = 3.0
```

괄호로 묶인 `const` 선언 목록에서는 첫 번째 ConstSpec을 제외한 나머지 ConstSpec에서 식 목록을 생략할 수 있다. 이러한 빈 목록은 바로 앞선 가장 가까운 비어 있지 않은 식 목록과 그 타입(있는 경우)을 텍스트로 그대로 치환한 것과 같다. 따라서 식 목록을 생략하는 것은 이전 목록을 반복하는 것과 동일하다. 식별자의 개수는 이전 목록의 식 개수와 같아야 한다. [`iota` 상수 생성기](/Declarations%20and%20scope/iota.html)와 함께 이 메커니즘을 사용하면 연속된 값을 간편하게 선언할 수 있다:

```go
const (
	Sunday = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Partyday
	numberOfDays  // 이 상수는 내보내지지 않는다
)
```
