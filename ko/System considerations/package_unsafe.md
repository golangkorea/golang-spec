# [unsafe 패키지](#package-unsafe)

컴파일러가 알고 있으며 [임포트 경로](/Packages/import_declarations.html) `"unsafe"`를 통해 접근할 수 있는 내장 패키지 `unsafe`는 타입 시스템을 위반하는 연산을 포함한 저수준 프로그래밍 기능을 제공한다. `unsafe`를 사용하는 패키지는 타입 안전성을 수동으로 철저히 검증해야 하며, 이식성이 없을 수 있다. 이 패키지는 다음과 같은 인터페이스를 제공한다:

<pre class="grammar">
package unsafe

type ArbitraryType int  // shorthand for an arbitrary Go type; it is not a real type
type Pointer *ArbitraryType

func Alignof(variable ArbitraryType) uintptr
func Offsetof(selector ArbitraryType) uintptr
func Sizeof(variable ArbitraryType) uintptr

type IntegerType int  // shorthand for an integer type; it is not a real type
func Add(ptr Pointer, len IntegerType) Pointer
func Slice(ptr *ArbitraryType, len IntegerType) []ArbitraryType
func SliceData(slice []ArbitraryType) *ArbitraryType
func String(ptr *byte, len IntegerType) string
func StringData(str string) *byte
</pre>

`Pointer`는 [포인터 타입](/Types/pointer_types.html)이지만 `Pointer` 값은 [역참조](/Expressions/address_operators.html)할 수 없다. 어떤 포인터이든 또는 [기저 타입](/Properties%20of%20types%20and%20values/underlying_types.html)이 `uintptr`인 어떤 값이든 기저 타입이 `Pointer`인 타입으로 [변환](/Expressions/conversions.html)할 수 있으며, 그 반대도 가능하다. 각각의 타입이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)인 경우, 각 타입 집합의 모든 타입은 동일한 기저 타입을 가져야 하며, 그 기저 타입은 각각 `uintptr`와 `Pointer`여야 한다. `Pointer`와 `uintptr` 사이의 변환이 미치는 효과는 구현에 의해 정의된다.

```go
var f float64
bits = *(*uint64)(unsafe.Pointer(&f))

type ptr unsafe.Pointer
bits = *(*uint64)(ptr(&f))

func f[P ~*B, B any](p P) uintptr {
	return uintptr(unsafe.Pointer(p))
}

var p ptr = nil
```

함수 `Alignof`와 `Sizeof`는 임의의 타입의 식 `x`를 받아, 마치 `var v = x`로 가상의 변수 `v`가 선언된 것처럼 그 `v`의 정렬과 크기를 각각 반환한다.

함수 `Offsetof`는 `s` 또는 `*s`로 지칭되는 struct의 필드 `f`를 나타내는 (괄호로 감싸져 있을 수 있는) [선택자](/Expressions/selectors.html) `s.f`를 받아, struct 주소에 대한 상대적인 필드 오프셋을 바이트 단위로 반환한다. `f`가 [임베딩된 필드](/Types/struct_types.html)인 경우, struct의 필드들을 거치면서 포인터 간접 참조 없이 도달할 수 있어야 한다. 필드 `f`를 가진 struct `s`에 대해 다음이 성립한다:

```go
uintptr(unsafe.Pointer(&s)) + unsafe.Offsetof(s.f) == uintptr(unsafe.Pointer(&s.f))
```

컴퓨터 아키텍처는 메모리 주소가 *정렬(aligned)*될 것을 요구할 수 있다; 즉, 변수의 주소가 어떤 인자, 곧 변수 타입의 *정렬*의 배수여야 할 수 있다. 함수 `Alignof`는 임의의 타입의 변수를 나타내는 식을 받아 그 변수의(타입의) 정렬을 바이트 단위로 반환한다. 변수 `x`에 대해 다음이 성립한다:

```go
uintptr(unsafe.Pointer(&x)) % unsafe.Alignof(x) == 0
```

타입 `T`(의 변수)는 `T`가 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)이거나 가변 크기의 요소 또는 필드를 포함하는 배열 타입이나 struct 타입인 경우 *가변 크기(variable size)*를 가진다. 그렇지 않으면 크기는 *상수(constant)*이다. `Alignof`, `Offsetof`, `Sizeof`의 호출은 그 인자(`Offsetof`의 경우 선택자 식 `s.f`의 struct `s`)가 상수 크기 타입일 때 `uintptr` 타입의 컴파일 시점 [상수 식](/Expressions/constant_expressions.html)이 된다.

함수 `Add`는 `ptr`에 `len`을 더하여 갱신된 포인터 `unsafe.Pointer(uintptr(ptr) + uintptr(len))`을 반환한다 [[Go 1.17](/Appendix/language_versions.html#go-117)]. `len` 인자는 [정수 타입](/Types/numeric_types.html)이거나 타입 없는 [상수](/Constants/)여야 한다. 상수 `len` 인자는 `int` 타입의 값으로 [표현 가능](/Properties%20of%20types%20and%20values/representability.html)해야 한다; 타입 없는 상수인 경우 `int` 타입이 부여된다. `Pointer`의 [유효한 사용](https://go.dev/pkg/unsafe#Pointer) 규칙은 여전히 적용된다.

함수 `Slice`는 기저 배열이 `ptr`에서 시작하고 길이와 용량이 `len`인 슬라이스를 반환한다. `Slice(ptr, len)`은 다음과 동등하다:

```go
(*[len]ArbitraryType)(unsafe.Pointer(ptr))[:]
```

단, 특수한 경우로 `ptr`이 `nil`이고 `len`이 0이면 `Slice`는 `nil`을 반환한다 [[Go 1.17](/Appendix/language_versions.html#go-117)].

`len` 인자는 [정수 타입](/Types/numeric_types.html)이거나 타입 없는 [상수](/Constants/)여야 한다. 상수 `len` 인자는 음수가 아니어야 하며 `int` 타입의 값으로 [표현 가능](/Properties%20of%20types%20and%20values/representability.html)해야 한다; 타입 없는 상수인 경우 `int` 타입이 부여된다. 실행 시점에 `len`이 음수이거나, `ptr`이 `nil`이고 `len`이 0이 아니면 [런타임 패닉](/Run-time%20panics/)이 발생한다 [[Go 1.17](/Appendix/language_versions.html#go-117)].

함수 `SliceData`는 `slice` 인자의 기저 배열에 대한 포인터를 반환한다. 슬라이스의 용량 `cap(slice)`가 0이 아니면, 그 포인터는 `&slice[:1][0]`이다. `slice`가 `nil`이면 결과는 `nil`이다. 그렇지 않으면 명세되지 않은 메모리 주소를 가리키는 `nil`이 아닌 포인터이다 [[Go 1.20](/Appendix/language_versions.html#go-120)].

함수 `String`은 기저 바이트가 `ptr`에서 시작하고 길이가 `len`인 `string` 값을 반환한다. `ptr`과 `len` 인자에는 함수 `Slice`와 동일한 요구 사항이 적용된다. `len`이 0이면 결과는 빈 문자열 `""`이다. Go 문자열은 불변이므로 `String`에 전달된 바이트는 이후에 수정되어서는 안 된다. [[Go 1.20](/Appendix/language_versions.html#go-120)]

함수 `StringData`는 `str` 인자의 기저 바이트에 대한 포인터를 반환한다. 빈 문자열에 대한 반환값은 명세되지 않으며 `nil`일 수 있다. Go 문자열은 불변이므로 `StringData`가 반환한 바이트는 수정되어서는 안 된다 [[Go 1.20](/Appendix/language_versions.html#go-120)].
