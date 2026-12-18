# [변수](#variables)

변수는 *값*을 보관하기 위한 저장 위치이다. 허용되는 값의 집합은 변수의 *[타입](/Types/)*에 의해 결정된다.

[변수 선언](/Declarations%20and%20scope/variable_declarations.html), 또는 함수 매개변수와 반환값의 경우 [함수 선언](/Declarations%20and%20scope/function_declarations.html)이나 [함수 리터럴](/Expressions/function_literals.html)의 시그니처가 이름 있는 변수를 위한 저장 공간을 예약한다. 내장 함수 [`new`](/Built-in%20functions/allocation.html)를 호출하거나 [합성 리터럴](/Expressions/composite_literals.html)의 주소를 취하면 실행 시점에 변수를 위한 저장 공간을 할당한다. 이러한 익명 변수는 (경우에 따라 암묵적인) [포인터 간접 참조](/Expressions/address_operators.html)를 통해 참조된다.

[배열](/Types/array_types.html), [슬라이스](/Types/slice_types.html), [struct](/Types/struct_types.html) 타입의 *구조화된(structured)* 변수는 개별적으로 [주소를 지정](/Expressions/address_operators.html)할 수 있는 요소와 필드를 가진다. 이러한 각 요소는 변수처럼 동작한다.

변수의 *정적 타입(static type)* (또는 단순히 *타입*)은 선언에 주어진 타입, `new` 호출이나 합성 리터럴에 제공된 타입, 또는 구조화된 변수 요소의 타입이다. interface 타입의 변수는 이와 구별되는 *동적 타입(dynamic type)*도 가지는데, 이는 실행 시점에 변수에 할당된 값의 (인터페이스가 아닌) 타입이다(단, 값이 타입이 없는 미리 선언된 식별자 `nil`인 경우는 제외한다). 동적 타입은 실행 중에 바뀔 수 있지만, interface 변수에 저장된 값은 항상 변수의 정적 타입에 [할당 가능](/Properties%20of%20types%20and%20values/assignability.html)하다.

```go
var x interface{}  // x는 nil이며 정적 타입 interface{}를 가진다
var v *T           // v는 nil 값을 가지며 정적 타입은 *T이다
x = 42             // x는 값 42를 가지며 동적 타입은 int이다
x = v              // x는 값 (*T)(nil)을 가지며 동적 타입은 *T이다
```

변수의 값은 [식](/Expressions/)에서 변수를 참조함으로써 가져온다. 이는 변수에 가장 최근에 [할당된](/Statements/assignment_statements.html) 값이다. 아직 변수에 값이 할당되지 않았다면 그 값은 해당 타입의 [제로값](/Program%20initialization%20and%20execution/the_zero_value.html)이다.
