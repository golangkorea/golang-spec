# [함수 선언](#function-declarations)

함수 선언은 식별자인 *함수 이름*을 함수에 바인딩한다.

<pre class="ebnf">
<a id="FunctionDecl">FunctionDecl</a> = "func" <a href="#FunctionName">FunctionName</a> [ <a href="/Declarations%20and%20scope/type_parameter_declarations.html#TypeParameters">TypeParameters</a> ] <a href="/Types/function_types.html#Signature">Signature</a> [ <a href="#FunctionBody">FunctionBody</a> ] .
<a id="FunctionName">FunctionName</a> = <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> .
<a id="FunctionBody">FunctionBody</a> = <a href="/Blocks/#Block">Block</a> .
</pre>

함수의 [시그니처](/Types/function_types.html)가 결과 매개변수를 선언하고 있으면, 함수 본문의 문 목록은 반드시 [종결문](/Statements/terminating_statements.html)으로 끝나야 한다.

```go
func IndexRune(s string, r rune) int {
	for i, c := range s {
		if c == r {
			return i
		}
	}
	// 유효하지 않음: return 문이 누락됨
}
```

함수 선언이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)를 지정하는 경우, 함수 이름은 *제네릭 함수(generic function)*를 나타낸다 [[Go 1.18](/Appendix/language_versions.html#go-118)]. 제네릭 함수는 호출되거나 값으로 사용되기 전에 반드시 [인스턴스화](/Expressions/instantiations.html)되어야 한다.

```go
func min[T ~int|~float64](x, y T) T {
	if x < y {
		return x
	}
	return y
}
```

타입 매개변수가 없는 함수 선언은 본문을 생략할 수 있다. 이러한 선언은 어셈블리 루틴처럼 Go 외부에서 구현된 함수에 대한 시그니처를 제공한다.

```go
func flushICache(begin, end uintptr)  // 외부에서 구현됨
```
