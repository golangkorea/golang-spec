# [라벨 범위](#label-scopes)

라벨은 [라벨 문](/Statements/labeled_statements.html)에 의해 선언되며, ["break"](/Statements/break_statements.html), ["continue"](/Statements/continue_statements.html), ["goto"](/Statements/goto_statements.html) 문에서 사용된다. 정의한 뒤 한 번도 사용하지 않는 라벨은 허용되지 않는다. 다른 식별자들과 달리, 라벨은 블록 범위를 따르지 않으며 라벨이 아닌 식별자와 충돌하지 않는다. 라벨의 범위는 라벨이 선언된 함수의 본문이며, 중첩된 함수의 본문은 제외한다.
