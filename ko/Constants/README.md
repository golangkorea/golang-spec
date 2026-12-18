# [상수](#constants)

상수에는 *불리언 상수*, *룬 상수*, *정수 상수*, *부동 소수점 상수*, *복소수 상수*, *문자열 상수*가 있다. 룬, 정수, 부동 소수점, 복소수 상수를 통칭하여 *숫자 상수(numeric constants)*라 부른다.

상수 값은 [룬](/Lexical%20elements/rune_literals.html), [정수](/Lexical%20elements/integer_literals.html), [부동 소수점](/Lexical%20elements/floating-point_literals.html), [허수](/Lexical%20elements/imaginary_literals.html), 또는 [문자열](/Lexical%20elements/string_literals.html) 리터럴, 상수를 나타내는 식별자, [상수 식](/Expressions/constant_expressions.html), 결과가 상수인 [변환](/Expressions/conversions.html), 또는 상수 인자에 적용된 `min`이나 `max`, [특정 값](/System%20considerations/package_unsafe.html)에 적용된 `unsafe.Sizeof`, [일부 식](/Built-in%20functions/length_and_capacity.html)에 적용된 `cap`이나 `len`, 복소수 상수에 적용된 `real`과 `imag`, 숫자 상수에 적용된 `complex`와 같은 일부 내장 함수의 결과값으로 표현된다. 불리언 진릿값은 미리 선언된 상수 `true`와 `false`로 표현된다. 미리 선언된 식별자 [iota](/Declarations%20and%20scope/iota.html)는 정수 상수를 나타낸다.

일반적으로 복소수 상수는 [상수 식](/Expressions/constant_expressions.html)의 한 형태이며 해당 절에서 다룬다.

숫자 상수는 임의 정밀도의 정확한 값을 나타내며 오버플로우되지 않는다. 따라서 IEEE 754의 음의 영(-0), 무한대, NaN(not-a-number) 값을 나타내는 상수는 없다.

상수는 [타입이 있을](/Types/) 수도 있고 *타입이 없을(untyped)* 수도 있다. 리터럴 상수, `true`, `false`, `iota`, 그리고 타입 없는 상수 피연산자만 포함하는 특정 [상수 식](/Expressions/constant_expressions.html)은 타입이 없다.

상수에는 [상수 선언](/Declarations%20and%20scope/constant_declarations.html)이나 [변환](/Expressions/conversions.html)을 통해 명시적으로 타입을 부여할 수 있으며, [변수 선언](/Declarations%20and%20scope/variable_declarations.html)이나 [할당문](/Statements/assignment_statements.html)에서 사용되거나 [식](/Expressions/)의 피연산자로 사용될 때 암묵적으로 타입이 부여될 수도 있다. 상수 값을 해당 타입의 값으로 [표현](/Properties%20of%20types%20and%20values/representability.html)할 수 없다면 오류가 발생한다. 그 타입이 타입 매개변수인 경우, 상수는 해당 타입 매개변수의 비상수 값으로 변환된다.

타입 없는 상수는 명시적 타입이 없는 `i := 0`과 같은 [짧은 변수 선언](/Declarations%20and%20scope/short_variable_declarations.html)처럼 타입이 있는 값이 필요한 문맥에서 암묵적으로 변환되는 대상 타입인 *기본 타입(default type)*을 가진다. 타입 없는 상수의 기본 타입은 불리언, 룬, 정수, 부동 소수점, 복소수, 문자열 상수인지에 따라 각각 `bool`, `rune`, `int`, `float64`, `complex128`, 또는 `string`이다.

구현 제한: 언어 명세상 숫자 상수는 임의 정밀도를 가지지만, 컴파일러는 제한된 정밀도를 가진 내부 표현을 사용하여 구현할 수 있다. 그렇더라도 모든 구현은 반드시 다음을 만족해야 한다:

- 정수 상수를 최소 256비트로 표현한다.
- 복소수 상수의 각 부분을 포함한 부동 소수점 상수를 최소 256비트의 가수와 최소 16비트의 부호 있는 이진 지수로 표현한다.
- 정수 상수를 정확하게 표현할 수 없는 경우 오류를 발생시킨다.
- 오버플로우로 인해 부동 소수점 또는 복소수 상수를 표현할 수 없는 경우 오류를 발생시킨다.
- 정밀도 제한으로 인해 부동 소수점 또는 복소수 상수를 표현할 수 없는 경우 가장 가까운 표현 가능한 상수로 반올림한다.

이 요구사항들은 리터럴 상수와 [상수 식](/Expressions/constant_expressions.html)의 평가 결과 모두에 적용된다.
