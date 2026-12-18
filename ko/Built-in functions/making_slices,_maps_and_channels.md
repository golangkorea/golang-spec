# [슬라이스, map과 채널 생성](#making-slices-maps-and-channels)

내장 함수 `make`는 슬라이스, map, 채널 타입 또는 타입 매개변수여야 하는 타입 `T`를 첫 번째 인자로 받으며, 선택적으로 그 뒤에 타입별 식 목록이 따라온다. 이 함수는 `*T`가 아니라 `T` 타입의 값을 반환한다. 메모리는 [초기값](/Program%20initialization%20and%20execution/the_zero_value.html) 절에서 설명하는 대로 초기화된다.

<pre class="grammar">
Call             Type T            Result

make(T, n)       slice             slice of type T with length n and capacity n
make(T, n, m)    slice             slice of type T with length n and capacity m

make(T)          map               map of type T
make(T, n)       map               map of type T with initial space for approximately n elements

make(T)          channel           unbuffered channel of type T
make(T, n)       channel           buffered channel of type T, buffer size n

make(T, n)       type parameter    see below
make(T, n, m)    type parameter    see below
</pre>

첫 번째 인자가 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)인 경우, 그 타입 집합에 속한 모든 타입은 동일한 기저 타입을 가져야 하며 이는 슬라이스 또는 map 타입이어야 한다. 또는 채널 타입이 있는 경우에는 오직 채널 타입만 있어야 하고, 모두 동일한 요소 타입을 가져야 하며, 채널 방향이 서로 충돌하지 않아야 한다.

크기 인자 `n`과 `m` 각각은 [정수 타입](/Types/numeric_types.html)이거나, 정수 타입만을 포함하는 [타입 집합](/Types/interface_types.html)을 가지거나, 타입 없는 [상수](/Constants/)여야 한다. 상수 크기 인자는 음수가 아니어야 하고 `int` 타입의 값으로 [표현 가능](/Properties%20of%20types%20and%20values/representability.html)해야 하며, 타입 없는 상수라면 `int` 타입이 부여된다. `n`과 `m`이 모두 제공되고 상수인 경우, `n`은 `m`보다 크지 않아야 한다. 슬라이스와 채널의 경우, 런타임에 `n`이 음수이거나 `m`보다 크면 [런타임 패닉](/Run-time%20panics/)이 발생한다.

```go
s := make([]int, 10, 100)       // len(s) == 10, cap(s) == 100인 슬라이스
s := make([]int, 1e3)           // len(s) == cap(s) == 1000인 슬라이스
s := make([]int, 1<<63)         // 허용되지 않음: len(s)가 int 타입의 값으로 표현될 수 없음
s := make([]int, 10, 0)         // 허용되지 않음: len(s) > cap(s)
c := make(chan int, 10)         // 버퍼 크기가 10인 채널
m := make(map[string]int, 100)  // 약 100개의 요소를 위한 초기 공간을 갖는 map
```

map 타입과 크기 힌트 `n`으로 `make`를 호출하면 `n`개의 map 요소를 담을 초기 공간을 갖는 map이 생성된다. 정확한 동작은 구현에 따라 달라진다.
