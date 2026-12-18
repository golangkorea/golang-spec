# [평가 순서](#order-of-evaluation)

패키지 수준에서는 [초기화 의존성](/Program%20initialization%20and%20execution/package_initialization.html)이 [변수 선언](/Declarations%20and%20scope/variable_declarations.html)에 있는 개별 초기화 식의 평가 순서를 결정한다. 그 외의 경우 식, 할당, 또는 [return 문](/Statements/return_statements.html)의 [피연산자](/Expressions/operands.html)를 평가할 때, 모든 함수 호출, 메서드 호출, [수신 연산](/Expressions/receive_operator.html), 그리고 [이항 논리 연산](/Expressions/logical_operators.html)은 어휘적으로 왼쪽에서 오른쪽 순서로 평가된다.

예를 들어 다음 (함수 지역) 할당에서

```go
y[f()], ok = g(z || h(), i()+x[j()], <-c), k()
```

함수 호출과 통신은 `f()`, (`z`가 false로 평가되는 경우) `h()`, `i()`, `j()`, `<-c`, `g()`, 그리고 `k()` 순서로 일어난다. 그러나 어휘적으로 요구되는 경우를 제외하면, `x`의 평가 및 인덱싱과 `y`, `z`의 평가에 비해 이러한 이벤트들이 일어나는 순서는 명세되지 않는다. 예를 들어 `g`는 그 인자들이 평가되기 전에 호출될 수 없다.

```go
a := 1
f := func() int { a++; return a }
x := []int{a, f()}            // x는 [1, 2] 또는 [2, 2]가 될 수 있다: a와 f() 사이의 평가 순서는 명세되지 않는다
m := map[int]int{a: 1, a: 2}  // m은 {2: 1} 또는 {2: 2}가 될 수 있다: 두 map 할당 사이의 평가 순서는 명세되지 않는다
n := map[int]int{a: f()}      // n은 {2: 3} 또는 {3: 3}이 될 수 있다: 키와 값 사이의 평가 순서는 명세되지 않는다
```

패키지 수준에서는 초기화 의존성이 개별 초기화 식에 대한 왼쪽에서 오른쪽 규칙보다 우선하지만, 각 식 내부의 피연산자에 대해서는 그렇지 않다:

```go
var a, b, c = f() + v(), g(), sqr(u()) + v()

func f() int        { return c }
func g() int        { return a }
func sqr(x int) int { return x*x }

// 함수 u와 v는 다른 모든 변수 및 함수와 독립적이다
```

함수 호출은 `u()`, `sqr()`, `v()`, `f()`, `v()`, `g()` 순서로 일어난다.

단일 식 내부의 부동 소수점 연산은 연산자의 결합 법칙(associativity)에 따라 평가된다. 명시적 괄호는 기본 결합 법칙을 재정의하여 평가에 영향을 미친다. 식 `x + (y + z)`에서는 `x`를 더하기 전에 덧셈 `y + z`가 먼저 수행된다.
