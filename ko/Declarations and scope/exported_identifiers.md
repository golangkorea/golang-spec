# [내보낸 식별자](#exported-identifiers)

식별자는 다른 패키지에서 접근할 수 있도록 *내보낼(exported)* 수 있다. 다음 두 조건을 모두 만족하면 식별자는 내보낸 식별자가 된다:

1. 식별자 이름의 첫 번째 문자가 유니코드 대문자(유니코드 문자 범주 Lu)이고;
2. 식별자가 [패키지 블록](/Blocks/)에 선언되어 있거나 [필드 이름](/Types/struct_types.html) 또는 [메서드 이름](/Types/interface_types.html#MethodName)이다.

그 밖의 모든 식별자는 내보내지지 않는다.
