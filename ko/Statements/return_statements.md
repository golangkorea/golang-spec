# [return 문](#return-statements)

함수 `F` 내의 "return" 문은 `F`의 실행을 종료하며, 선택적으로 하나 이상의 결과 값을 제공한다. `F`에 의해 [지연(defer)](/Statements/defer_statements.html)된 모든 함수는 `F`가 호출자에게 반환되기 전에 실행된다.

<pre class="ebnf">
<a id="ReturnStmt">ReturnStmt</a> = "return" [ <a href="/Declarations%20and%20scope/constant_declarations.html#ExpressionList">ExpressionList</a> ] .
</pre>

결과 타입이 없는 함수에서는 "return" 문이 어떠한 결과 값도 지정해서는 안 된다.

```go
func noResult() {
	return
}
```

결과 타입이 있는 함수에서 값을 반환하는 데는 세 가지 방법이 있다:

1. 반환 값 또는 값들을 "return" 문에 명시적으로 나열할 수 있다. 각 식은 단일 값이어야 하며 함수의 결과 타입에서 대응하는 요소에 [할당 가능](/Properties%20of%20types%20and%20values/assignability.html)해야 한다.

   ```go
   func simpleF() int {
   	return 2
   }

   func complexF1() (re float64, im float64) {
   	return -7.0, -4.0
   }
   ```
2. "return" 문 안의 식 목록은 다중 값을 반환하는 함수에 대한 단일 호출일 수 있다. 그 효과는 해당 함수에서 반환된 각 값이 각자의 타입을 가진 임시 변수에 할당된 뒤, 이 변수들을 나열하는 "return" 문이 이어져 앞선 경우의 규칙이 적용되는 것과 같다.

   ```go
   func complexF2() (re float64, im float64) {
   	return complexF1()
   }
   ```
3. 함수의 결과 타입이 [결과 매개변수](/Types/function_types.html)의 이름을 지정하고 있다면 식 목록을 비워 둘 수 있다. 결과 매개변수는 일반적인 지역 변수처럼 동작하며 함수는 필요에 따라 그 변수에 값을 할당할 수 있다. "return" 문은 이 변수들의 값을 반환한다.

   ```go
   func complexF3() (re float64, im float64) {
   	re = 7.0
   	im = 4.0
   	return
   }

   func (devnull) Write(p []byte) (n int, _ error) {
   	n = len(p)
   	return
   }
   ```

어떻게 선언되었는지와 관계없이, 모든 결과 값은 함수에 진입할 때 해당 타입의 [제로값](/Program%20initialization%20and%20execution/the_zero_value.html)으로 초기화된다. 결과를 지정하는 "return" 문은 지연된 함수들이 실행되기 전에 결과 매개변수를 설정한다.

구현 제한사항: 컴파일러는 반환 위치의 [범위](/Declarations%20and%20scope/) 내에 결과 매개변수와 같은 이름을 가진 다른 개체(상수, 타입 또는 변수)가 있는 경우, "return" 문에서 빈 식 목록을 허용하지 않을 수 있다.

```go
func f(n int) (res int, err error) {
	if _, err := f(n-1); err != nil {
		return  // 허용되지 않는 return 문: err가 가려짐
	}
	return
}
```
