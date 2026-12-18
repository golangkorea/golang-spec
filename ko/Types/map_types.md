# [map 타입](#map-types)

map은 요소 타입(element type)이라 불리는 한 타입의 요소들이 순서 없이 모여 있는 그룹으로, 키 타입(key type)이라 불리는 다른 타입의 고유한 *키(key)* 집합으로 색인된다. 초기화되지 않은 map의 [값](/Properties%20of%20types%20and%20values/representation_of_values.html)은 `nil`이다.

<pre class="ebnf">
<a id="MapType">MapType</a> = "map" "[" <a href="#KeyType">KeyType</a> "]" <a href="/Types/array_types.html#ElementType">ElementType</a> .
<a id="KeyType">KeyType</a> = <a href="/Types/#Type">Type</a> .
</pre>

키 타입의 피연산자에 대해서는 [비교 연산자](/Expressions/comparison_operators.html) `==`와 `!=`가 완전히 정의되어 있어야 한다. 따라서 키 타입은 함수, map, 슬라이스일 수 없다. 키 타입이 인터페이스 타입인 경우, 이러한 비교 연산자들은 동적 키 값에 대해 정의되어 있어야 하며, 그렇지 않으면 [런타임 패닉](/Run-time%20panics/)이 발생한다.

```go
map[string]int
map[*T]struct{ x, y float64 }
map[string]interface{}
```

map 요소의 개수를 map의 길이라고 한다. map `m`의 길이는 내장 함수 [`len`](/Built-in%20functions/length_and_capacity.html)을 사용하여 알아낼 수 있으며 실행 중에 바뀔 수 있다. 실행 중에 [할당](/Statements/assignment_statements.html)을 사용하여 요소를 추가하고 [인덱스 식](/Expressions/index_expressions.html)으로 요소를 조회할 수 있으며, [`delete`](/Built-in%20functions/deletion_of_map_elements.html) 및 [`clear`](/Built-in%20functions/clear.html) 내장 함수로 요소를 제거할 수 있다.

새롭고 비어 있는 map 값은 내장 함수 [`make`](/Built-in%20functions/making_slices,_maps_and_channels.html)를 사용하여 만들 수 있으며, 이 함수는 map 타입과 선택적인 용량 힌트(capacity hint)를 인자로 받는다:

```go
make(map[string]int)
make(map[string]int, 100)
```

초기 용량은 map의 크기를 제한하지 않는다. `nil` map인 경우를 제외하면, map은 저장되는 항목의 수에 맞게 커진다. `nil` map은 요소를 추가할 수 없다는 점을 제외하면 빈 map과 동등하다.
