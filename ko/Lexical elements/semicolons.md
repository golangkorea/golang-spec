# [세미콜론](#semicolons)

형식 문법은 여러 생성 규칙에서 종결자로 세미콜론 `";"`을 사용한다. Go 프로그램은 다음 두 규칙에 따라 이러한 세미콜론의 대부분을 생략할 수 있다:

1. 입력을 토큰으로 나눌 때, 줄의 마지막 토큰이 다음 중 하나이면 그 토큰 바로 뒤에 세미콜론이 토큰 스트림에 자동으로 삽입된다:

   - [식별자](/Lexical%20elements/identifiers.html)
   - [정수](/Lexical%20elements/integer_literals.html), [부동 소수점](/Lexical%20elements/floating-point_literals.html), [허수](/Lexical%20elements/imaginary_literals.html), [룬](/Lexical%20elements/rune_literals.html), 또는 [문자열](/Lexical%20elements/string_literals.html) 리터럴
   - [예약어](/Lexical%20elements/keywords.html) `break`, `continue`, `fallthrough`, `return` 중 하나
   - [연산자와 구두점](/Lexical%20elements/operators_and_punctuation.html) `++`, `--`, `)`, `]`, `}` 중 하나
2. 복잡한 문이 한 줄에 들어갈 수 있도록 닫는 `")"` 또는 `"}"` 앞에서는 세미콜론을 생략할 수 있다.

관용적인 사용을 반영하여, 이 문서의 코드 예제에서는 위 규칙에 따라 세미콜론을 생략한다.
