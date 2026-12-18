# [크기와 정렬 보증](#size-and-alignment-guarantees)

[숫자 타입](/Types/numeric_types.html)에 대해서는 다음과 같은 크기가 보증된다:

<pre class="grammar">
type                                 size in bytes

byte, uint8, int8                     1
uint16, int16                         2
uint32, int32, float32                4
uint64, int64, float64, complex64     8
complex128                           16
</pre>

다음과 같은 최소 정렬 특성이 보증된다:

1. 임의의 타입의 변수 `x`에 대해: `unsafe.Alignof(x)`는 최소 1이다.
2. struct 타입의 변수 `x`에 대해: `unsafe.Alignof(x)`는 `x`의 각 필드 `f`에 대한 `unsafe.Alignof(x.f)` 값들 중 가장 큰 값이지만, 최소 1이다.
3. 배열 타입의 변수 `x`에 대해: `unsafe.Alignof(x)`는 배열의 요소 타입을 갖는 변수의 정렬과 같다.

struct 타입이나 배열 타입이 크기가 0보다 큰 필드(또는 배열의 경우 요소)를 포함하지 않으면, 그 타입의 크기는 0이다. 크기가 0인 서로 다른 두 변수는 메모리에서 같은 주소를 가질 수 있다.
