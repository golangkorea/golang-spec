# [메서드 값](#method-values)

식 `x`가 정적 타입 `T`를 가지고 `M`이 타입 `T`의 [메서드 집합](/Properties%20of%20types%20and%20values/method_sets.html)에 속하면, `x.M`을 *메서드 값*이라 부른다. 메서드 값 `x.M`은 `x.M`의 메서드 호출과 동일한 인자로 호출할 수 있는 함수 값이다. 식 `x`는 메서드 값을 평가하는 동안 평가되어 저장되며, 저장된 복사본은 나중에 실행될 수 있는 모든 호출에서 리시버로 사용된다.

```go
type S struct { *T }
type T int
func (t T) M() { print(t) }

t := new(T)
s := S{T: t}
f := t.M                    // 리시버 *t가 평가되어 f에 저장된다
g := s.M                    // 리시버 *(s.T)가 평가되어 g에 저장된다
*t = 42                     // f와 g에 저장된 리시버에는 영향을 주지 않는다
```

타입 `T`는 인터페이스 타입일 수도 있고 비인터페이스 타입일 수도 있다.

위 [메서드 식](/Expressions/method_expressions.html)에서의 논의와 마찬가지로, 리시버의 타입이 `T`인 메서드 `Mv`와 리시버의 타입이 `*T`인 메서드 `Mp`, 두 개의 메서드를 가진 struct 타입 `T`를 생각해 보자.

```go
type T struct {
	a int
}
func (tv  T) Mv(a int) int         { return 0 }  // 값 리시버
func (tp *T) Mp(f float32) float32 { return 1 }  // 포인터 리시버

var t T
var pt *T
func makeT() T
```

다음 식

```go
t.Mv
```

은 다음 타입의 함수 값을 생성한다.

```go
func(int) int
```

다음 두 호출은 동등하다:

```go
t.Mv(7)
f := t.Mv; f(7)
```

마찬가지로, 다음 식

```go
pt.Mp
```

은 다음 타입의 함수 값을 생성한다.

```go
func(float32) float32
```

[선택자](/Expressions/selectors.html)와 마찬가지로, 포인터를 사용하여 값 리시버를 가진 비인터페이스 메서드를 참조하면 그 포인터가 자동으로 역참조된다: `pt.Mv`는 `(*pt).Mv`와 동등하다.

[메서드 호출](/Expressions/calls.html)과 마찬가지로, 주소를 취할 수 있는 값을 사용하여 포인터 리시버를 가진 비인터페이스 메서드를 참조하면 그 값의 주소를 자동으로 취한다: `t.Mp`는 `(&t).Mp`와 동등하다.

```go
f := t.Mv; f(7)   // t.Mv(7)과 같다
f := pt.Mp; f(7)  // pt.Mp(7)과 같다
f := pt.Mv; f(7)  // (*pt).Mv(7)과 같다
f := t.Mp; f(7)   // (&t).Mp(7)과 같다
f := makeT().Mp   // 유효하지 않음: makeT()의 결과는 주소를 취할 수 없다
```

위의 예는 비인터페이스 타입을 사용하지만, interface 타입의 값으로부터 메서드 값을 만드는 것도 허용된다.

```go
var i interface { M(int) } = myVal
f := i.M; f(7)  // i.M(7)과 같다
```
