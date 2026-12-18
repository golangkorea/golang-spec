# [주석](#comments)

주석은 프로그램의 문서화 역할을 한다. 두 가지 형태가 있다:

1. *줄 주석(Line comments)*은 문자 시퀀스 `//`로 시작하여 줄의 끝에서 종료된다.
2. *일반 주석(General comments)*은 문자 시퀀스 `/*`로 시작하여 그다음에 처음 등장하는 문자 시퀀스 `*/`에서 종료된다.

주석은 [룬](/Lexical%20elements/rune_literals.html) 또는 [문자열 리터럴](/Lexical%20elements/string_literals.html) 내부, 또는 다른 주석 내부에서 시작할 수 없다. 개행 문자를 포함하지 않는 일반 주석은 공백(space)처럼 동작한다. 그 밖의 모든 주석은 개행 문자(newline)처럼 동작한다.
