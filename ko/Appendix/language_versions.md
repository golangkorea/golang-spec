# [언어 버전](#language-versions)

[Go 1 호환성 보장](https://go.dev/doc/go1compat)은 Go 1 명세에 맞추어 작성된 프로그램이 해당 명세의 수명 동안 변경 없이 계속 올바르게 컴파일되고 실행됨을 보장한다. 더 일반적으로, 언어에 조정이 이루어지고 기능이 추가됨에 따라 호환성 보장은 특정 Go 언어 버전에서 동작하는 Go 프로그램이 이후의 모든 버전에서도 계속 동작하도록 보장한다.

예를 들어, 2진 정수 리터럴에 접두사 `0b`를 사용할 수 있는 기능은 Go 1.13에서 도입되었으며, [정수 리터럴](/Lexical%20elements/integer_literals.html) 절에 [[Go 1.13](#go-113)]으로 표시되어 있다. 컴파일러가 사용하는 암묵적 또는 필수 언어 버전이 Go 1.13보다 오래된 경우, `0b1011`과 같은 정수 리터럴을 포함하는 소스 코드는 거부된다.

다음 표는 Go 1 이후에 도입된 기능에 필요한 최소 언어 버전을 설명한다.

## [Go 1.9](#go-19)

- [별칭 선언](/Declarations%20and%20scope/type_declarations.html#alias-declarations)을 사용하여 타입에 대한 별칭 이름을 선언할 수 있다.

## [Go 1.13](#go-113)

- [정수 리터럴](/Lexical%20elements/integer_literals.html)은 2진 및 8진 리터럴에 각각 접두사 `0b`, `0B` 및 `0o`, `0O`를 사용할 수 있다.
- 16진 [부동 소수점 리터럴](/Lexical%20elements/floating-point_literals.html)은 접두사 `0x`와 `0X`를 사용하여 작성할 수 있다.
- [허수 접미사](/Lexical%20elements/imaginary_literals.html) `i`는 10진 리터럴뿐만 아니라 모든(2진, 10진, 16진) 정수 또는 부동 소수점 리터럴과 함께 사용할 수 있다.
- 모든 숫자 리터럴의 자릿수는 밑줄 `_`을 사용하여 [구분](/Lexical%20elements/integer_literals.html)(그룹화)할 수 있다.
- [시프트 연산](/Expressions/operators.html)에서 시프트 횟수는 부호 있는 정수 타입일 수 있다.

## [Go 1.14](#go-114)

- 서로 다른 [임베딩된 인터페이스](/Types/interface_types.html#embedded-interfaces)를 통해 메서드를 두 번 이상 임베딩해도 에러가 아니다.

## [Go 1.17](#go-117)

- 슬라이스와 배열의 요소 타입이 일치하고 배열의 길이가 슬라이스보다 길지 않다면, 슬라이스를 배열 포인터로 [변환](/Expressions/conversions.html)할 수 있다.
- 내장 [`unsafe` 패키지](/System%20considerations/package_unsafe.html)에 새 함수 `Add`와 `Slice`가 포함된다.

## [Go 1.18](#go-118)

1.18 릴리스는 언어에 다형성 함수와 타입("제네릭")을 추가한다. 구체적으로:

- [연산자와 구두점](/Lexical%20elements/operators_and_punctuation.html) 집합에 새 토큰 `~`가 포함된다.
- 함수 및 타입 선언이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)를 선언할 수 있다.
- interface 타입이 (인터페이스의 타입 이름뿐만 아니라) [임의의 타입을 임베딩](/Types/interface_types.html#general-interfaces)할 수 있으며, 합집합 및 `~T` 타입 요소도 포함할 수 있다.
- [미리 선언된](/Declarations%20and%20scope/predeclared_identifiers.html) 타입 집합에 새 타입 `any`와 `comparable`이 포함된다.

## [Go 1.20](#go-120)

- 슬라이스와 배열의 요소 타입이 일치하고 배열의 길이가 슬라이스보다 길지 않다면, 슬라이스를 배열로 [변환](/Expressions/conversions.html)할 수 있다.
- 내장 [`unsafe` 패키지](/System%20considerations/package_unsafe.html)에 새 함수 `SliceData`, `String`, `StringData`가 포함된다.
- 타입 인자가 엄격하게 비교 가능하지 않더라도, (일반 인터페이스와 같은) [비교 가능한 타입](/Expressions/comparison_operators.html)이 `comparable` 제약을 만족할 수 있다.

## [Go 1.21](#go-121)

- [미리 선언된](/Declarations%20and%20scope/predeclared_identifiers.html) 함수 집합에 새 함수 `min`, `max`, `clear`가 포함된다.
- [타입 추론](/Expressions/type_inference.html)이 추론을 위해 인터페이스 메서드의 타입을 사용한다. 또한 변수에 할당되거나 다른(제네릭일 수 있는) 함수에 인자로 전달되는 제네릭 함수의 타입 인자도 추론한다.

## [Go 1.22](#go-122)

- ["for" 문](/Statements/for_statements.html)에서 각 반복마다 동일한 변수를 공유하는 대신 자신만의 반복 변수 집합을 가진다.
- ["range" 절](/Statements/for_statements.html#for-statements-with-range-clause)이 있는 "for" 문이 0부터 상한까지의 정수 값을 순회할 수 있다.

## [Go 1.23](#go-123)

- ["range" 절](/Statements/for_statements.html#for-statements-with-range-clause)이 있는 "for" 문이 range 식으로 이터레이터 함수를 허용한다.

## [Go 1.24](#go-124)

- [별칭 선언](/Declarations%20and%20scope/type_declarations.html#alias-declarations)이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)를 선언할 수 있다.

## [Go 1.27](#go-127)

- 함수 [타입 추론](/Expressions/type_inference.html)이 함수를 포함하는 모든 [할당 문맥](/Properties%20of%20types%20and%20values/assignability.html)에 적용된다.
- [메서드 선언](/Declarations%20and%20scope/method_declarations.html)이 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)를 선언할 수 있다.
- struct [합성 리터럴](/Expressions/composite_literals.html)의 키는 struct의(최상위) 필드 이름뿐만 아니라 해당 struct 타입에 대해 유효한 모든 필드 [선택자](/Expressions/selectors.html)일 수 있다.
