# [switch 문](#switch-statements)

"Switch" 문은 다중 분기 실행을 제공한다. 어떤 분기를 실행할지 결정하기 위해 식이나 타입을 "switch" 내부의 "case"들과 비교한다.

<pre class="ebnf">
<a id="SwitchStmt">SwitchStmt</a> = <a href="#ExprSwitchStmt">ExprSwitchStmt</a> | <a href="#TypeSwitchStmt">TypeSwitchStmt</a> .
</pre>

스위치에는 식 스위치(expression switch)와 타입 스위치(type switch) 두 가지 형태가 있다. 식 스위치에서는 case들이 switch 식의 값과 비교되는 식을 포함한다. 타입 스위치에서는 case들이 특별한 표기가 붙은 switch 식의 타입과 비교되는 타입을 포함한다. switch 문에서 switch 식은 정확히 한 번 평가된다.

## [식 스위치](#expression-switches)

식 스위치에서는 switch 식이 평가된 후, 상수일 필요가 없는 case 식들이 왼쪽에서 오른쪽, 위에서 아래 순서로 평가된다. switch 식과 일치하는 첫 번째 case 식이 해당 case의 문들의 실행을 유발하며, 나머지 case들은 건너뛴다. 일치하는 case가 없고 "default" case가 있으면 그 case의 문들이 실행된다. default case는 최대 하나만 있을 수 있으며 "switch" 문 안의 어디에나 나타날 수 있다. switch 식이 생략되면 불리언 값 `true`와 동등하다.

<pre class="ebnf">
<a id="ExprSwitchStmt">ExprSwitchStmt</a> = "switch" [ <a href="/Statements/#SimpleStmt">SimpleStmt</a> ";" ] [ <a href="/Expressions/operators.html#Expression">Expression</a> ] "{" { <a href="#ExprCaseClause">ExprCaseClause</a> } "}" .
<a id="ExprCaseClause">ExprCaseClause</a> = <a href="#ExprSwitchCase">ExprSwitchCase</a> ":" <a href="/Blocks/#StatementList">StatementList</a> .
<a id="ExprSwitchCase">ExprSwitchCase</a> = "case" <a href="/Declarations%20and%20scope/constant_declarations.html#ExpressionList">ExpressionList</a> | "default" .
</pre>

switch 식이 타입 없는 상수로 평가되면, 먼저 암묵적으로 자체의 [기본 타입](/Constants/)으로 [변환](/Expressions/conversions.html)된다. 미리 선언된 타입 없는 값 `nil`은 switch 식으로 사용할 수 없다. switch 식의 타입은 [비교 가능](/Expressions/comparison_operators.html)해야 한다.

case 식이 타입 없는 경우, 먼저 암묵적으로 switch 식의 타입으로 [변환](/Expressions/conversions.html)된다. (변환되었을 수도 있는) 각 case 식 `x`와 switch 식의 값 `t`에 대해, `x == t`는 유효한 [비교](/Expressions/comparison_operators.html)여야 한다.

달리 말하면, switch 식은 명시적 타입 없이 임시 변수 `t`를 선언하고 초기화하는 데 사용된 것처럼 취급되며, 각 case 식 `x`가 같은지 검사하는 대상이 바로 그 `t`의 값이다.

case 절 또는 default 절에서, 마지막 비어 있지 않은 문은 이 절의 끝에서 다음 절의 첫 번째 문으로 제어가 흘러가야 함을 나타내는 ([라벨](/Statements/labeled_statements.html)이 붙을 수도 있는) ["fallthrough" 문](/Statements/fallthrough_statements.html)일 수 있다. 그렇지 않으면 제어는 "switch" 문의 끝으로 흐른다. "fallthrough" 문은 식 스위치의 마지막 절을 제외한 모든 절의 마지막 문으로 나타날 수 있다.

switch 식 앞에는 간단한 문이 올 수 있으며, 이는 식이 평가되기 전에 실행된다.

```go
switch tag {
default: s3()
case 0, 1, 2, 3: s1()
case 4, 5, 6, 7: s2()
}

switch x := f(); {  // switch 식이 생략되면 "true"를 의미한다
case x < 0: return -x
default: return x
}

switch {
case x < y: f1()
case x < z: f2()
case x == 4: f3()
}
```

구현 제한 사항: 컴파일러는 동일한 상수로 평가되는 여러 case 식을 허용하지 않을 수 있다. 예를 들어, 현재의 컴파일러들은 case 식에 중복된 정수, 부동 소수점, 또는 문자열 상수를 허용하지 않는다.

## [타입 스위치](#type-switches)

타입 스위치는 값 대신 타입을 비교한다. 그 외에는 식 스위치와 유사하다. 이는 실제 타입 대신 `type` 키워드를 사용하는 [타입 단언](/Expressions/type_assertions.html) 형태의 특별한 switch 식으로 표시된다:

```go
switch x.(type) {
// case들
}
```

그러면 case들은 실제 타입 `T`를 식 `x`의 동적 타입과 대조한다. 타입 단언에서와 마찬가지로, `x`는 [interface 타입](/Types/interface_types.html)이어야 하지만 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)는 아니어야 하며, case에 나열된 비인터페이스 타입 `T`는 각각 `x`의 타입을 구현해야 한다. 타입 스위치의 case들에 나열된 타입들은 모두 [서로 달라야](/Properties%20of%20types%20and%20values/type_identity.html) 한다.

<pre class="ebnf">
<a id="TypeSwitchStmt">TypeSwitchStmt</a>  = "switch" [ <a href="/Statements/#SimpleStmt">SimpleStmt</a> ";" ] <a href="#TypeSwitchGuard">TypeSwitchGuard</a> "{" { <a href="#TypeCaseClause">TypeCaseClause</a> } "}" .
<a id="TypeSwitchGuard">TypeSwitchGuard</a> = [ <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> ":=" ] <a href="/Expressions/primary_expressions.html#PrimaryExpr">PrimaryExpr</a> "." "(" "type" ")" .
<a id="TypeCaseClause">TypeCaseClause</a>  = <a href="#TypeSwitchCase">TypeSwitchCase</a> ":" <a href="/Blocks/#StatementList">StatementList</a> .
<a id="TypeSwitchCase">TypeSwitchCase</a>  = "case" <a href="/Types/#TypeList">TypeList</a> | "default" .
</pre>

TypeSwitchGuard에는 [짧은 변수 선언](/Declarations%20and%20scope/short_variable_declarations.html)이 포함될 수 있다. 이 형태가 사용되면, 해당 변수는 각 절의 [암묵적 블록](/Blocks/) 내 TypeSwitchCase의 끝에서 선언된다. 정확히 하나의 타입을 나열한 case가 있는 절에서는 변수가 그 타입을 가지며, 그렇지 않은 경우에는 변수가 TypeSwitchGuard 내 식의 타입을 가진다.

타입 대신, case에 미리 선언된 식별자 [`nil`](/Declarations%20and%20scope/predeclared_identifiers.html)을 사용할 수 있다. 이 case는 TypeSwitchGuard의 식이 `nil` 인터페이스 값일 때 선택된다. `nil` case는 최대 하나만 있을 수 있다.

타입이 `interface{}`인 식 `x`가 주어졌을 때, 다음 타입 스위치는:

```go
switch i := x.(type) {
case nil:
	printString("x is nil")                // i의 타입은 x의 타입(interface{})이다
case int:
	printInt(i)                            // i의 타입은 int이다
case float64:
	printFloat64(i)                        // i의 타입은 float64이다
case func(int) float64:
	printFunction(i)                       // i의 타입은 func(int) float64이다
case bool, string:
	printString("type is bool or string")  // i의 타입은 x의 타입(interface{})이다
default:
	printString("don't know the type")     // i의 타입은 x의 타입(interface{})이다
}
```

다음과 같이 고쳐 쓸 수 있다:

```go
v := x  // x는 정확히 한 번 평가된다
if v == nil {
	i := v                                 // i의 타입은 x의 타입(interface{})이다
	printString("x is nil")
} else if i, isInt := v.(int); isInt {
	printInt(i)                            // i의 타입은 int이다
} else if i, isFloat64 := v.(float64); isFloat64 {
	printFloat64(i)                        // i의 타입은 float64이다
} else if i, isFunc := v.(func(int) float64); isFunc {
	printFunction(i)                       // i의 타입은 func(int) float64이다
} else {
	_, isBool := v.(bool)
	_, isString := v.(string)
	if isBool || isString {
		i := v                         // i의 타입은 x의 타입(interface{})이다
		printString("type is bool or string")
	} else {
		i := v                         // i의 타입은 x의 타입(interface{})이다
		printString("don't know the type")
	}
}
```

case의 타입으로 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)나 [제네릭 타입](/Declarations%20and%20scope/type_declarations.html)을 사용할 수 있다. [인스턴스화](/Expressions/instantiations.html) 시점에 그 타입이 switch 내의 다른 항목과 중복되는 것으로 판명되면, 첫 번째로 일치하는 case가 선택된다.

```go
func f[P any](x any) int {
	switch x.(type) {
	case P:
		return 0
	case string:
		return 1
	case []P:
		return 2
	case []byte:
		return 3
	default:
		return 4
	}
}

var v1 = f[string]("foo")   // v1 == 0
var v2 = f[byte]([]byte{})  // v2 == 2
```

타입 스위치 가드(type switch guard) 앞에는 간단한 문이 올 수 있으며, 이는 가드가 평가되기 전에 실행된다.

"fallthrough" 문은 타입 스위치에서 허용되지 않는다.
