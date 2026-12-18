# [포인터 타입](#pointer-types)

포인터 타입은 주어진 타입의 [변수](/Variables/)를 가리키는 모든 포인터의 집합을 나타내며, 이 주어진 타입을 포인터의 *기반 타입(base type)*이라고 부른다. 초기화되지 않은 포인터의 [값](/Properties%20of%20types%20and%20values/representation_of_values.html)은 `nil`이다.

<pre class="ebnf">
<a id="PointerType">PointerType</a> = "*" <a href="#BaseType">BaseType</a> .
<a id="BaseType">BaseType</a>    = <a href="/Types/#Type">Type</a> .
</pre>

```go
*Point
*[4]int
```
