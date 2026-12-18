# [함수 타입](#function-types)

함수 타입은 동일한 매개변수 타입과 결과 타입을 가진 모든 함수의 집합을 나타낸다. 초기화되지 않은 함수 타입 변수의 [값](/Properties%20of%20types%20and%20values/representation_of_values.html)은 `nil`이다.

<pre class="ebnf">
<a id="FunctionType">FunctionType</a>  = "func" <a href="#Signature">Signature</a> .
<a id="Signature">Signature</a>     = <a href="#Parameters">Parameters</a> [ <a href="#Result">Result</a> ] .
<a id="Result">Result</a>        = <a href="#Parameters">Parameters</a> | <a href="/Types/#Type">Type</a> .
<a id="Parameters">Parameters</a>    = "(" [ <a href="#ParameterList">ParameterList</a> [ "," ] ] ")" .
<a id="ParameterList">ParameterList</a> = <a href="#ParameterDecl">ParameterDecl</a> { "," <a href="#ParameterDecl">ParameterDecl</a> } .
<a id="ParameterDecl">ParameterDecl</a> = [ <a href="/Declarations%20and%20scope/constant_declarations.html#IdentifierList">IdentifierList</a> ] [ "..." ] <a href="/Types/#Type">Type</a> .
</pre>

매개변수 또는 결과 목록 내에서 이름(IdentifierList)은 모두 존재하거나 모두 생략되어야 한다. 이름이 존재하는 경우, 각 이름은 지정된 타입의 항목(매개변수 또는 결과) 하나를 나타내며 시그니처 내에서 [빈 식별자](/Declarations%20and%20scope/blank_identifier.html)가 아닌 모든 이름은 반드시 [고유](/Declarations%20and%20scope/uniqueness_of_identifiers.html)해야 한다. 이름이 생략된 경우, 각 타입은 해당 타입의 항목 하나를 나타낸다. 매개변수 목록과 결과 목록은 항상 괄호로 묶지만, 이름 없는 결과가 정확히 하나만 있는 경우에는 괄호 없이 타입만으로 표기할 수 있다.

함수 시그니처의 마지막 입력 매개변수는 타입 앞에 `...`가 붙을 수 있다. 이러한 매개변수를 가진 함수를 *가변 인자(variadic)* 함수라고 하며, 해당 매개변수에 대해 0개 이상의 인자로 호출할 수 있다.

```go
func()
func(x int) int
func(a, _ int, z float32) bool
func(a, b int, z float32) (bool)
func(prefix string, values ...int)
func(a, b int, z float64, opt ...interface{}) (success bool)
func(int, int, float64) (float64, *[]int)
func(n int) func(p *T)
```
