# [defer 문](#defer-statements)

"defer" 문은 실행이 둘러싼 함수가 반환되는 순간까지 지연되는 함수를 호출한다. 둘러싼 함수가 반환되는 경우는 [return 문](/Statements/return_statements.html)을 실행했거나, [함수 본문](/Declarations%20and%20scope/function_declarations.html)의 끝에 도달했거나, 또는 해당하는 고루틴이 [패닉 상태](/Built-in%20functions/handling_panics.html)가 되었을 때이다.

<pre class="ebnf">
<a id="DeferStmt">DeferStmt</a> = "defer" <a href="/Expressions/operators.html#Expression">Expression</a> .
</pre>

식은 함수 또는 메서드 호출이어야 하며, 괄호로 묶을 수 없다. 내장 함수의 호출은 [식 문](/Statements/expression_statements.html)과 동일한 제한을 받는다.

"defer" 문이 실행될 때마다, 호출에 대한 함수 값과 매개변수는 [평소처럼 평가되고](/Expressions/calls.html) 새로 저장되지만 실제 함수가 호출되지는 않는다. 대신 지연된 함수들은 둘러싼 함수가 반환되기 직전에, 지연된 순서의 역순으로 호출된다. 즉, 둘러싼 함수가 명시적인 [return 문](/Statements/return_statements.html)을 통해 반환하는 경우, 지연된 함수들은 그 return 문에 의해 결과 매개변수가 설정된 *후*, 그러나 함수가 호출자에게 반환되기 *전에* 실행된다. 지연된 함수 값이 `nil`로 평가되면, "defer" 문이 실행될 때가 아니라 해당 함수가 호출될 때 실행이 [패닉 상태](/Built-in%20functions/handling_panics.html)가 된다.

예를 들어, 지연된 함수가 [함수 리터럴](/Expressions/function_literals.html)이고 둘러싼 함수에 리터럴 내부의 범위에 속하는 [이름이 지정된 결과 매개변수](/Types/function_types.html)가 있다면, 지연된 함수는 결과 매개변수가 반환되기 전에 이에 접근하여 수정할 수 있다. 지연된 함수에 반환값이 있는 경우, 함수가 완료될 때 그 반환값들은 버려진다. ([패닉 처리](/Built-in%20functions/handling_panics.html) 절도 참고하라.)

```go
lock(l)
defer unlock(l)  // 잠금 해제는 둘러싼 함수가 반환되기 전에 일어난다

// 둘러싼 함수가 반환되기 전에 3 2 1 0을 출력한다
for i := 0; i <= 3; i++ {
	defer fmt.Print(i)
}

// f는 42를 반환한다
func f() (result int) {
	defer func() {
		// result는 return 문에 의해 6으로 설정된 후에 접근된다
		result *= 7
	}()
	return 6
}
```
