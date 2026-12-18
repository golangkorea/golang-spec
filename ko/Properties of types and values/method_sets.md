# [메서드 집합](#method-sets)

타입의 *메서드 집합(method set)*은 해당 타입의 [피연산자](/Expressions/operands.html)에서 [호출](/Expressions/calls.html)할 수 있는 메서드를 결정한다. 모든 타입에는 그와 연관된 (비어 있을 수도 있는) 메서드 집합이 있다:

- [정의된 타입](/Declarations%20and%20scope/type_declarations.html#type-definitions) `T`의 메서드 집합은 리시버 타입이 `T`로 선언된 모든 [메서드](/Declarations%20and%20scope/method_declarations.html)로 구성된다.
- 정의된 타입 `T`(여기서 `T`는 포인터도 인터페이스도 아님)에 대한 포인터의 메서드 집합은 리시버가 `*T` 또는 `T`로 선언된 모든 메서드의 집합이다.
- [interface 타입](/Types/interface_types.html)의 메서드 집합은 해당 인터페이스의 [타입 집합](/Types/interface_types.html)에 속한 각 타입의 메서드 집합들의 교집합이다(그 결과 메서드 집합은 대개 인터페이스에 선언된 메서드들의 집합과 같다).

임베드된 필드를 포함하는 struct(및 struct에 대한 포인터)에는 [struct 타입](/Types/struct_types.html) 섹션에 설명된 추가 규칙이 적용된다. 그 밖의 다른 타입은 빈 메서드 집합을 가진다.

메서드 집합에서 각 메서드는 [빈](/Declarations%20and%20scope/blank_identifier.html) 식별자가 아닌 [고유한](/Declarations%20and%20scope/uniqueness_of_identifiers.html) [메서드 이름](/Types/interface_types.html#MethodName)을 가져야 한다.
