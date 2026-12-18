# [clear](#clear)

내장 함수 `clear`는 [map](/Types/map_types.html), [슬라이스](/Types/slice_types.html), 또는 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html) 타입의 인자를 받아 모든 요소를 삭제하거나 제로값으로 초기화한다 [[Go 1.21](/Appendix/language_versions.html#go-121)].

<pre class="grammar">
Call        Argument type     Result

clear(m)    map[K]T           deletes all entries, resulting in an
                              empty map (len(m) == 0)

clear(s)    []T               sets all elements up to the length of
                              <code>s</code> to the zero value of T

clear(t)    type parameter    see below
</pre>

`clear`의 인자 타입이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)인 경우, 그 타입 집합에 속한 모든 타입은 map 또는 슬라이스여야 하며, `clear`는 실제 타입 인자에 해당하는 연산을 수행한다.

map이나 슬라이스가 `nil`이면 `clear`는 아무런 동작도 하지 않는다(no-op).
