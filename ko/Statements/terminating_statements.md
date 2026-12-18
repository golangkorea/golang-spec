# [종결문](#terminating-statements)

*종결문(terminating statement)*은 [블록](/Blocks/) 내의 일반적인 제어 흐름을 중단한다. 다음의 문들이 종결문이다:

1. ["return"](/Statements/return_statements.html) 문 또는 ["goto"](/Statements/goto_statements.html) 문.


2. 내장 함수 [`panic`](/Built-in%20functions/handling_panics.html)의 호출.


3. 문 목록이 종결문으로 끝나는 [블록](/Blocks/).


4. 다음 조건을 만족하는 ["if" 문](/Statements/if_statements.html):

   - "else" 분기가 존재하고,
   - 두 분기 모두 종결문이다.
5. 다음 조건을 만족하는 ["for" 문](/Statements/for_statements.html):

   - 해당 "for" 문을 참조하는 "break" 문이 없고,
   - 루프 조건이 없으며,
   - "for" 문이 range 절을 사용하지 않는다.
6. 다음 조건을 만족하는 ["switch" 문](/Statements/switch_statements.html):

   - 해당 "switch" 문을 참조하는 "break" 문이 없고,
   - default case가 있으며,
   - default를 포함한 각 case의 문 목록이 종결문 또는 (라벨이 붙을 수 있는) ["fallthrough" 문](/Statements/fallthrough_statements.html)으로 끝난다.
7. 다음 조건을 만족하는 ["select" 문](/Statements/select_statements.html):

   - 해당 "select" 문을 참조하는 "break" 문이 없고,
   - default가 존재하는 경우 이를 포함한 각 case의 문 목록이 종결문으로 끝난다.
8. 종결문에 라벨을 붙인 [라벨 문](/Statements/labeled_statements.html).

그 외의 모든 문은 종결문이 아니다.

[문 목록](/Blocks/)이 비어 있지 않고, 목록의 마지막 비어 있지 않은 문이 종결문이면 그 문 목록은 종결문으로 끝난다.
