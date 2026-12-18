# [map 요소 삭제](#deletion-of-map-elements)

내장 함수 `delete`는 [map](/Types/map_types.html) `m`에서 키 `k`를 가진 요소를 제거한다. 값 `k`는 반드시 `m`의 키 타입에 [할당 가능](/Properties%20of%20types%20and%20values/assignability.html)해야 한다.

<pre class="grammar">
delete(m, k)  // remove element m[k] from map m
</pre>

`m`의 타입이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)인 경우, 그 타입 집합에 속한 모든 타입은 map이어야 하며, 모두 동일한 키 타입을 가져야 한다.

map `m`이 `nil`이거나 요소 `m[k]`가 존재하지 않으면 `delete`는 아무런 동작도 하지 않는다(no-op).
