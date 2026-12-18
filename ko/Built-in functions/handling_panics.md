# [패닉 처리](#handling-panics)

두 내장 함수 `panic`과 `recover`는 [런타임 패닉](/Run-time%20panics/)과 프로그램에서 정의한 오류 조건을 보고하고 처리하는 데 쓰인다.

<pre class="grammar">
func panic(interface{})
func recover() interface{}
</pre>

함수 `F`를 실행하는 도중 `panic`을 명시적으로 호출하거나 [런타임 패닉](/Run-time%20panics/)이 발생하면 `F`의 실행이 종료된다. 그런 다음 `F`에 의해 [지연된(deferred)](/Statements/defer_statements.html) 함수들이 평소처럼 실행된다. 이어서 `F`의 호출자가 실행한 지연된 함수들이 실행되고, 이런 식으로 실행 중인 고루틴의 최상위 함수에 의해 지연된 함수까지 거슬러 올라가며 실행된다. 그 시점에 프로그램이 종료되고 `panic` 인자의 값을 포함한 오류 상태가 보고된다. 이러한 종료 과정을 *패닉(panicking)*이라고 한다.

```go
panic(42)
panic("unreachable")
panic(Error("cannot parse"))
```

`recover` 함수는 프로그램이 패닉 상태인 고루틴의 동작을 제어할 수 있게 해 준다. 함수 `G`가 `recover`를 호출하는 함수 `D`를 지연시키고, `G`가 실행 중인 것과 동일한 고루틴의 함수에서 패닉이 발생했다고 가정하자. 지연된 함수들의 실행이 `D`에 도달하면, `D`에서 호출한 `recover`의 반환값은 `panic` 호출에 전달된 값이 된다. `D`가 새로운 `panic`을 일으키지 않고 정상적으로 반환하면 패닉 과정이 멈춘다. 이 경우 `G`와 `panic` 호출 사이에서 호출된 함수들의 상태는 폐기되고 정상 실행이 재개된다. 그런 다음 `D` 이전에 `G`에 의해 지연된 모든 함수들이 실행되며, `G`는 호출자에게 반환함으로써 실행을 종료한다.

고루틴이 패닉 상태가 아니거나 `recover`가 지연된 함수에 의해 직접 호출되지 않은 경우 `recover`의 반환값은 `nil`이다. 반대로, 고루틴이 패닉 상태이고 `recover`가 지연된 함수에 의해 직접 호출되었다면 `recover`의 반환값은 `nil`이 아님이 보장된다. 이를 보장하기 위해 `nil` 인터페이스 값(또는 타입 없는 `nil`)으로 `panic`을 호출하면 [런타임 패닉](/Run-time%20panics/)이 발생한다.

아래 예제의 `protect` 함수는 함수 인자 `g`를 호출하고 `g`로 인해 발생하는 런타임 패닉으로부터 호출자를 보호한다.

```go
func protect(g func()) {
	defer func() {
		log.Println("done")  // 패닉이 발생해도 Println은 정상적으로 실행된다
		if x := recover(); x != nil {
			log.Printf("run time panic: %v", x)
		}
	}()
	log.Println("start")
	g()
}
```
