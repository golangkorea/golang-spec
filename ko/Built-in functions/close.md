# [close](#close)

채널 `ch`에 대해 내장 함수 `close(ch)`는 해당 채널에 더 이상 값을 송신하지 않음을 기록한다. `ch`가 수신 전용 채널이면 오류가 발생한다. 이미 닫힌 채널에 값을 송신하거나 다시 닫으면 [런타임 패닉](/Run-time%20panics/)이 발생한다. `nil` 채널을 닫아도 [런타임 패닉](/Run-time%20panics/)이 발생한다. `close`를 호출한 뒤 이전에 송신된 모든 값이 수신되고 나면, 수신 연산은 블로킹 없이 해당 채널 타입의 제로값을 반환한다. 다중 값 [수신 연산](/Expressions/receive_operator.html)은 수신한 값과 함께 채널이 닫혔는지 여부를 나타내는 값을 반환한다.

`close`의 인자 타입이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)인 경우, 그 타입 집합에 속한 모든 타입은 채널이어야 한다. 그 채널들 중 하나라도 수신 전용 채널이면 오류가 발생한다.
