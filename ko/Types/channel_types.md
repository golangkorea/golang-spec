# [채널 타입](#channel-types)

채널은 [동시에 실행되는 함수들](/Statements/go_statements.html)이 지정된 요소 타입의 값을 [송신](/Statements/send_statements.html)하고 [수신](/Expressions/receive_operator.html)함으로써 통신할 수 있는 메커니즘을 제공한다. 초기화되지 않은 채널의 [값](/Properties%20of%20types%20and%20values/representation_of_values.html)은 `nil`이다.

<pre class="ebnf">
<a id="ChannelType">ChannelType</a> = ( "chan" | "chan" "&lt;-" | "&lt;-" "chan" ) <a href="/Types/array_types.html#ElementType">ElementType</a> .
</pre>

선택적인 `<-` 연산자는 채널의 *방향(direction)*, 즉 *송신(send)* 또는 *수신(receive)*을 지정한다. 방향이 주어지면 채널은 *단방향(directional)*이고, 그렇지 않으면 *양방향(bidirectional)*이다. 채널은 [할당](/Statements/assignment_statements.html)이나 명시적 [변환](/Expressions/conversions.html)을 통해 송신 전용 또는 수신 전용으로 제한될 수 있다.

```go
chan T          // 타입 T의 값을 송신하고 수신하는 데 모두 사용할 수 있음
chan<- float64  // float64 값을 송신하는 데만 사용할 수 있음
<-chan int      // int 값을 수신하는 데만 사용할 수 있음
```

`<-` 연산자는 가능한 가장 왼쪽의 `chan`과 결합한다:

```go
chan<- chan int    // chan<- (chan int)와 같음
chan<- <-chan int  // chan<- (<-chan int)와 같음
<-chan <-chan int  // <-chan (<-chan int)와 같음
chan (<-chan int)
```

새롭고 초기화된 채널 값은 내장 함수 [`make`](/Built-in%20functions/making_slices,_maps_and_channels.html)를 사용하여 만들 수 있으며, 이 함수는 채널 타입과 선택적인 *용량(capacity)*을 인자로 받는다:

```go
make(chan int, 100)
```

요소 개수로 주어지는 용량은 채널 내 버퍼의 크기를 설정한다. 용량이 0이거나 생략된 경우 채널은 버퍼가 없으며(unbuffered), 송신자와 수신자가 모두 준비되었을 때만 통신이 성공한다. 그렇지 않은 경우 채널은 버퍼가 있으며(buffered), 버퍼가 가득 차지 않았거나(송신 시) 비어 있지 않으면(수신 시) 블로킹 없이 통신이 성공한다. `nil` 채널은 결코 통신 준비 상태가 되지 않는다.

채널은 내장 함수 [`close`](/Built-in%20functions/close.html)로 닫을 수 있다. [수신 연산자](/Expressions/receive_operator.html)의 다중 값 할당 형식은 수신된 값이 채널이 닫히기 전에 송신되었는지 여부를 보고한다.

하나의 채널은 별도의 추가 동기화 없이도 임의의 수의 고루틴에 의해 [송신 문](/Statements/send_statements.html), [수신 연산](/Expressions/receive_operator.html), 그리고 내장 함수 [`cap`](/Built-in%20functions/length_and_capacity.html) 및 [`len`](/Built-in%20functions/length_and_capacity.html) 호출에 사용될 수 있다. 채널은 선입선출(FIFO) 큐처럼 동작한다. 예를 들어, 한 고루틴이 채널에 값을 보내고 두 번째 고루틴이 이를 수신하면, 값들은 송신된 순서대로 수신된다.
