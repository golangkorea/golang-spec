# [송신 문](#send-statements)

송신 문은 채널에 값을 보낸다. 채널 식은 [채널 타입](/Types/channel_types.html)이어야 하고, 채널 방향은 송신 연산을 허용해야 하며, 보내려는 값의 타입은 채널의 요소 타입에 [할당 가능](/Properties%20of%20types%20and%20values/assignability.html)해야 한다.

<pre class="ebnf">
<a id="SendStmt">SendStmt</a> = <a href="#Channel">Channel</a> "&lt;-" <a href="/Expressions/operators.html#Expression">Expression</a> .
<a id="Channel">Channel</a>  = <a href="/Expressions/operators.html#Expression">Expression</a> .
</pre>

통신이 시작되기 전에 채널 식과 값 식이 모두 평가된다. 통신은 송신을 진행할 수 있을 때까지 블록된다. 버퍼가 없는 채널에 대한 송신은 수신자가 준비된 경우 진행할 수 있다. 버퍼가 있는 채널에 대한 송신은 버퍼에 공간이 있는 경우 진행할 수 있다. 닫힌 채널에 대한 송신은 [런타임 패닉](/Run-time%20panics/)을 일으키며 진행된다. `nil` 채널에 대한 송신은 영원히 블록된다.

```go
ch <- 3  // 값 3을 채널 ch로 보낸다
```

채널 식의 타입이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)인 경우, 그 타입 집합의 모든 타입은 송신 연산을 허용하는 채널 타입이어야 하고, 모두 동일한 요소 타입을 가져야 하며, 보내려는 값의 타입은 그 요소 타입에 할당 가능해야 한다.
