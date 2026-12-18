# [슬라이스 추가와 복사](#appending-to-and-copying-slices)

내장 함수 `append`와 `copy`는 일반적인 슬라이스 연산을 돕는다. 두 함수 모두에서 결과는 인자가 참조하는 메모리가 겹치는지 여부와 무관하다.

[가변 인자](/Types/function_types.html) 함수 `append`는 타입 `S`의 슬라이스 `s`에 0개 이상의 값 `x`를 추가하고, 역시 타입 `S`인 결과 슬라이스를 반환한다. 값 `x`는 타입 `...E`의 매개변수로 전달되며, 여기서 `E`는 `S`의 요소 타입이고 각각의 [매개변수 전달 규칙](/Expressions/passing_arguments_to__parameters.html)이 적용된다. 특별한 경우로, `append`는 첫 번째 인자로 `[]byte` 타입에 할당 가능한 슬라이스를, 두 번째 인자로 뒤에 `...`가 붙은 `string` 타입의 값을 받는 것도 허용한다. 이 형태는 문자열의 바이트들을 추가한다.

<pre class="grammar">
append(s S, x ...E) S  // E is the element type of S
</pre>

`S`가 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)인 경우, 그 타입 집합에 속한 모든 타입은 동일한 기저 슬라이스 타입 `[]E`를 가져야 한다.

`s`의 용량이 추가할 값들을 담기에 충분히 크지 않다면, `append`는 기존 슬라이스 요소들과 추가할 값들을 모두 담을 수 있는 충분히 큰 새로운 기저 배열을 [할당](/Built-in%20functions/allocation.html)한다. 그렇지 않다면 `append`는 기존 기저 배열을 재사용한다.

```go
s0 := []int{0, 0}
s1 := append(s0, 2)                // 단일 요소 추가         s1은 []int{0, 0, 2}
s2 := append(s1, 3, 5, 7)          // 다중 요소 추가         s2는 []int{0, 0, 2, 3, 5, 7}
s3 := append(s2, s0...)            // 슬라이스 추가          s3은 []int{0, 0, 2, 3, 5, 7, 0, 0}
s4 := append(s3[3:6], s3[2:]...)   // 중첩되는 슬라이스 추가 s4는 []int{3, 5, 7, 2, 3, 5, 7, 0, 0}

var t []interface{}
t = append(t, 42, 3.1415, "foo")   //                        t는 []interface{}{42, 3.1415, "foo"}

var b []byte
b = append(b, "bar"...)            // 문자열 내용 추가       b는 []byte{'b', 'a', 'r' }
```

`copy` 함수는 원본 `src`에서 대상 `dst`로 슬라이스 요소를 복사하고, 복사된 요소의 개수를 반환한다. 두 인자는 [동일한](/Properties%20of%20types%20and%20values/type_identity.html) 요소 타입 `E`를 가져야 하며 타입 `[]E`의 슬라이스에 할당 가능해야 한다. 복사되는 요소의 개수는 `len(src)`와 `len(dst)` 중 최솟값이다. 특별한 경우로, `copy`는 `[]byte` 타입에 할당 가능한 대상 인자와 `string` 타입의 원본 인자도 허용한다. 이 형태는 문자열의 바이트들을 바이트 슬라이스로 복사한다.

<pre class="grammar">
copy(dst, src []T) int
copy(dst []byte, src string) int
</pre>

인자 중 하나 또는 둘 모두의 타입이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)인 경우, 각각의 타입 집합에 속한 모든 타입은 동일한 기저 슬라이스 타입 `[]E`를 가져야 한다.

예제:

```go
var a = [...]int{0, 1, 2, 3, 4, 5, 6, 7}
var s = make([]int, 6)
var b = make([]byte, 5)
n1 := copy(s, a[0:])            // n1 == 6, s는 []int{0, 1, 2, 3, 4, 5}
n2 := copy(s, s[2:])            // n2 == 4, s는 []int{2, 3, 4, 5, 4, 5}
n3 := copy(b, "Hello, World!")  // n3 == 5, b는 []byte("Hello")
```
