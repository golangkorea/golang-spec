# [타입](#types)

타입은 값의 집합과 그 값에 고유한 연산 및 메서드를 결정한다. 타입은 이름이 있는 경우 *타입 이름(type name)*으로 표기할 수 있으며, 제네릭 타입인 경우에는 뒤에 [타입 인자](/Expressions/instantiations.html)가 반드시 따라와야 한다. 또한 기존 타입들로부터 타입을 구성하는 *타입 리터럴(type literal)*을 사용하여 타입을 지정할 수도 있다.

<pre class="ebnf">
<a id="Type">Type</a>     = <a href="#TypeName">TypeName</a> [ <a href="#TypeArgs">TypeArgs</a> ] | <a href="#TypeLit">TypeLit</a> | "(" <a href="#Type">Type</a> ")" .
<a id="TypeName">TypeName</a> = <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> | <a href="/Expressions/qualified_identifiers.html#QualifiedIdent">QualifiedIdent</a> .
<a id="TypeArgs">TypeArgs</a> = "[" <a href="#TypeList">TypeList</a> [ "," ] "]" .
<a id="TypeList">TypeList</a> = <a href="#Type">Type</a> { "," <a href="#Type">Type</a> } .
<a id="TypeLit">TypeLit</a>  = <a href="/Types/array_types.html#ArrayType">ArrayType</a> | <a href="/Types/struct_types.html#StructType">StructType</a> | <a href="/Types/pointer_types.html#PointerType">PointerType</a> | <a href="/Types/function_types.html#FunctionType">FunctionType</a> | <a href="/Types/interface_types.html#InterfaceType">InterfaceType</a> |
           <a href="/Types/slice_types.html#SliceType">SliceType</a> | <a href="/Types/map_types.html#MapType">MapType</a> | <a href="/Types/channel_types.html#ChannelType">ChannelType</a> .
</pre>

언어는 특정 타입 이름들을 [미리 선언한다](/Declarations%20and%20scope/predeclared_identifiers.html). 그 외의 타입 이름들은 [타입 선언](/Declarations%20and%20scope/type_declarations.html)이나 [타입 매개변수 목록](/Declarations%20and%20scope/type_parameter_declarations.html)을 통해 도입된다. 배열, 구조체, 포인터, 함수, 인터페이스, 슬라이스, 맵, 채널 타입과 같은 *합성 타입(composite types)*은 타입 리터럴을 사용하여 구성할 수 있다.

[미리 선언된](/Declarations%20and%20scope/predeclared_identifiers.html) 타입(`any` 제외), [정의된 타입](/Declarations%20and%20scope/type_declarations.html#type-definitions), 그리고 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)를 *명명된 타입(named types)*이라고 부른다. [별칭](/Declarations%20and%20scope/type_declarations.html#alias-declarations) 선언에 주어진 타입이 명명된 타입인 경우, 그 별칭은 명명된 타입을 나타낸다. 모든 명명된 타입은 [서로 구별된다](/Properties%20of%20types%20and%20values/type_identity.html).
