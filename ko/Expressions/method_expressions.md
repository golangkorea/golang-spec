# [메서드 식](#method-expressions)

`M`이 타입 `T`의 [메서드 집합](/Properties%20of%20types%20and%20values/method_sets.html)에 속하면, `T.M`은 `M`과 동일한 인자들 앞에 메서드의 리시버인 추가 인자가 붙어 일반 함수처럼 호출할 수 있는 함수이다.

<pre class="ebnf">
<a id="MethodExpr">MethodExpr</a>   = <a href="#ReceiverType">ReceiverType</a> "." <a href="/Types/interface_types.html#MethodName">MethodName</a> .
<a id="ReceiverType">ReceiverType</a> = <a href="/Types/#Type">Type</a> .
</pre>

리시버의 타입이 `T`인 메서드 `Mv`와 리시버의 타입이 `*T`인 메서드 `Mp`, 두 개의 메서드를 가진 struct 타입 `T`를 생각해 보자.

```go
type T struct {
	a int
}
func (tv  T) Mv(a int) int         { return 0 }  // 값 리시버
func (tp *T) Mp(f float32) float32 { return 1 }  // 포인터 리시버

var t T
```

다음 식

```go
T.Mv
```

은 `Mv`와 동등하지만 명시적 리시버를 첫 번째 인자로 가지는 함수를 생성하며, 시그니처는 다음과 같다.

```go
func(tv T, a int) int
```

이 함수는 명시적 리시버를 사용하여 일반 함수처럼 호출할 수 있으므로, 다음 다섯 가지 호출은 동등하다:

```go
t.Mv(7)
T.Mv(t, 7)
(T).Mv(t, 7)
f1 := T.Mv; f1(t, 7)
f2 := (T).Mv; f2(t, 7)
```

마찬가지로, 다음 식

```go
(*T).Mp
```

은 다음 시그니처를 가지는 `Mp`를 나타내는 함수 값을 생성한다.

```go
func(tp *T, f float32) float32
```

값 리시버를 가진 메서드에 대해서는 명시적 포인터 리시버를 가진 함수를 파생시킬 수 있으므로,

```go
(*T).Mv
```

은 다음 시그니처를 가지는 `Mv`를 나타내는 함수 값을 생성한다.

```go
func(tv *T, a int) int
```

이러한 함수는 리시버를 통해 간접적으로 참조하여 기저 메서드에 리시버로 전달할 값을 만든다. 메서드는 함수 호출에서 주소가 전달된 값을 덮어쓰지 않는다.

마지막 경우인 포인터 리시버 메서드에 대한 값 리시버 함수는, 포인터 리시버 메서드가 값 타입의 메서드 집합에 속하지 않으므로 허용되지 않는다.

메서드에서 파생된 함수 값은 함수 호출 문법으로 호출되며, 리시버는 호출의 첫 번째 인자로 제공된다. 즉, `f := T.Mv`가 주어졌을 때 `f`는 `t.f(7)`이 아니라 `f(t, 7)`로 호출된다. 리시버를 바인딩하는 함수를 만들려면 [함수 리터럴](/Expressions/function_literals.html) 또는 [메서드 값](/Expressions/method_values.html)을 사용하라.

interface 타입의 메서드로부터 함수 값을 파생시키는 것은 허용된다. 결과로 얻어지는 함수는 그 interface 타입의 명시적 리시버를 받는다.
