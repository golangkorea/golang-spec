# [부트스트래핑](#bootstrapping)

현재 구현체는 부트스트래핑 과정에서 유용한 몇 가지 내장 함수를 제공한다. 이 함수들은 명세의 완결성을 위해 문서화되어 있으나 언어에 계속 남아 있을지는 보장되지 않는다. 이 함수들은 결과를 반환하지 않는다.

<pre class="grammar">
Function   Behavior

print      prints all arguments; formatting of arguments is implementation-specific
println    like print but prints spaces between arguments and a newline at the end
</pre>

구현 제한: `print`와 `println`은 임의의 인자 타입을 모두 허용할 필요는 없지만, 불리언, 숫자, 문자열 [타입](/Types/)의 출력은 반드시 지원해야 한다.
