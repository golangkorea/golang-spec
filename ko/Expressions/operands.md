# [피연산자](#operands)

피연산자는 식에서 기본적인 값을 나타낸다. 피연산자는 리터럴, [상수](/Declarations%20and%20scope/constant_declarations.html)·[변수](/Declarations%20and%20scope/variable_declarations.html)·[함수](/Declarations%20and%20scope/function_declarations.html)를 나타내는 ([한정적](/Expressions/qualified_identifiers.html)일 수도 있으며) [빈 식별자](/Declarations%20and%20scope/blank_identifier.html)가 아닌 식별자, 또는 괄호로 묶인 식일 수 있다.

<pre class="ebnf">
<a id="Operand">Operand</a>     = <a href="#Literal">Literal</a> | <a href="#OperandName">OperandName</a> [ <a href="/Types/#TypeArgs">TypeArgs</a> ] | "(" <a href="/Expressions/operators.html#Expression">Expression</a> ")" .
<a id="Literal">Literal</a>     = <a href="#BasicLit">BasicLit</a> | <a href="/Expressions/composite_literals.html#CompositeLit">CompositeLit</a> | <a href="/Expressions/function_literals.html#FunctionLit">FunctionLit</a> .
<a id="BasicLit">BasicLit</a>    = <a href="/Lexical%20elements/integer_literals.html#int_lit">int_lit</a> | <a href="/Lexical%20elements/floating-point_literals.html#float_lit">float_lit</a> | <a href="/Lexical%20elements/imaginary_literals.html#imaginary_lit">imaginary_lit</a> | <a href="/Lexical%20elements/rune_literals.html#rune_lit">rune_lit</a> | <a href="/Lexical%20elements/string_literals.html#string_lit">string_lit</a> .
<a id="OperandName">OperandName</a> = <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> | <a href="/Expressions/qualified_identifiers.html#QualifiedIdent">QualifiedIdent</a> .
</pre>

[제네릭 함수](/Declarations%20and%20scope/function_declarations.html)를 나타내는 피연산자 이름 뒤에는 [타입 인자](/Expressions/instantiations.html) 목록이 올 수 있으며, 그 결과로 얻는 피연산자는 [인스턴스화된](/Expressions/instantiations.html) 함수이다.

[빈 식별자](/Declarations%20and%20scope/blank_identifier.html)는 [할당문](/Statements/assignment_statements.html)의 좌변에서만 피연산자로 나타날 수 있다.

구현 제약: 피연산자의 타입이 빈 [타입 집합](/Types/interface_types.html)을 가진 [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html)인 경우 컴파일러는 에러를 보고하지 않을 수 있다. 이러한 타입 매개변수를 가진 함수는 [인스턴스화](/Expressions/instantiations.html)할 수 없으며, 시도할 경우 인스턴스화 지점에서 에러가 발생한다.
