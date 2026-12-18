# [수신 연산자](#receive-operator)

[채널 타입](/Types/channel_types.html)의 피연산자 `ch`에 대해 수신 연산 `<-ch`의 값은 채널 `ch`로부터 수신한 값이다. 채널 방향은 수신 연산을 허용해야 하며, 수신 연산의 타입은 채널의 요소 타입이다. 이 식은 값을 사용할 수 있을 때까지 블록된다. `nil` 채널에서 수신하는 것은 영원히 블록된다. [닫힌](/Built-in%20functions/close.html) 채널에 대한 수신 연산은 언제나 즉시 진행될 수 있으며, 이전에 송신된 값들이 모두 수신된 이후에는 요소 타입의 [제로값](/Program%20initialization%20and%20execution/the_zero_value.html)을 반환한다.

```go
v1 := <-ch
v2 = <-ch
f(<-ch)
<-strobe  // 클럭 펄스를 기다리고 수신된 값을 버린다
```

피연산자 타입이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)인 경우, 그 타입 집합의 모든 타입은 수신 연산을 허용하는 채널 타입이어야 하며 모두 동일한 요소 타입을 가져야 하고, 그 요소 타입이 수신 연산의 타입이 된다.

다음과 같은 특수한 형태의 [할당문](/Statements/assignment_statements.html) 또는 초기화에 사용된 수신 식은

```go
x, ok = <-ch
x, ok := <-ch
var x, ok = <-ch
var x, ok T = <-ch
```

통신이 성공했는지 여부를 알리는 타입 없는 불리언 결과를 추가로 반환한다. `ok`의 값은 수신한 값이 채널에 대한 성공적인 송신 연산에 의해 전달된 경우 `true`이며, 채널이 닫혀 있고 비어 있어서 생성된 제로값인 경우 `false`이다.
