# [숫자 타입](#numeric-types)

*정수*, *부동 소수점*, *복소수* 타입은 각각 정수, 부동 소수점, 복소수 값의 집합을 나타낸다. 이들을 통틀어 *숫자 타입*이라고 부른다. 미리 선언된 아키텍처 독립적인 숫자 타입은 다음과 같다:

<pre class="grammar">
uint8       the set of all unsigned  8-bit integers (0 to 255)
uint16      the set of all unsigned 16-bit integers (0 to 65535)
uint32      the set of all unsigned 32-bit integers (0 to 4294967295)
uint64      the set of all unsigned 64-bit integers (0 to 18446744073709551615)

int8        the set of all signed  8-bit integers (-128 to 127)
int16       the set of all signed 16-bit integers (-32768 to 32767)
int32       the set of all signed 32-bit integers (-2147483648 to 2147483647)
int64       the set of all signed 64-bit integers (-9223372036854775808 to 9223372036854775807)

float32     the set of all IEEE 754 32-bit floating-point numbers
float64     the set of all IEEE 754 64-bit floating-point numbers

complex64   the set of all complex numbers with float32 real and imaginary parts
complex128  the set of all complex numbers with float64 real and imaginary parts

byte        alias for uint8
rune        alias for int32
</pre>

*n*비트 정수의 값은 *n*비트의 너비를 가지며 [2의 보수 산술](https://en.wikipedia.org/wiki/Two's_complement)을 사용하여 표현된다.

또한 구현에 따라 크기가 달라지는 미리 선언된 정수 타입 집합도 있다:

<pre class="grammar">
uint     either 32 or 64 bits
int      same size as uint
uintptr  an unsigned integer large enough to store the uninterpreted bits of a pointer value
</pre>

이식성 문제를 피하기 위해 `uint8`의 [별칭](/Declarations%20and%20scope/type_declarations.html#alias-declarations)인 `byte`와 `int32`의 별칭인 `rune`을 제외한 모든 숫자 타입은 [명명된 타입](/Types/)이며 따라서 서로 구별된다. 식이나 할당에서 서로 다른 숫자 타입이 함께 사용될 때는 명시적 변환이 필요하다. 예를 들어, `int32`와 `int`는 특정 아키텍처에서 같은 크기일 수는 있지만 같은 타입이 아니다.
