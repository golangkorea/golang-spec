# [선언과 범위](#declarations-and-scope)

*선언*은 [빈 식별자](/Declarations%20and%20scope/blank_identifier.html)가 아닌 식별자를 [상수](/Declarations%20and%20scope/constant_declarations.html), [타입](/Declarations%20and%20scope/type_declarations.html), [타입 매개변수](/Declarations%20and%20scope/type_parameter_declarations.html), [변수](/Declarations%20and%20scope/variable_declarations.html), [함수](/Declarations%20and%20scope/function_declarations.html), [라벨](/Statements/labeled_statements.html), 또는 [패키지](/Packages/import_declarations.html)에 바인딩한다. 프로그램 내 모든 식별자는 선언되어야 한다. 동일한 블록에서 같은 식별자를 두 번 선언할 수 없으며, 파일 블록과 패키지 블록 양쪽에 모두 선언할 수도 없다.

[빈 식별자](/Declarations%20and%20scope/blank_identifier.html)는 다른 식별자와 마찬가지로 선언에 사용할 수 있지만, 바인딩을 도입하지 않으므로 선언된 것은 아니다. 패키지 블록에서 식별자 `init`은 [`init` 함수](/Program%20initialization%20and%20execution/package_initialization.html) 선언에만 사용할 수 있으며, 빈 식별자와 마찬가지로 새로운 바인딩을 도입하지 않는다.

<pre class="ebnf">
<a id="Declaration">Declaration</a>  = <a href="/Declarations%20and%20scope/constant_declarations.html#ConstDecl">ConstDecl</a> | <a href="/Declarations%20and%20scope/type_declarations.html#TypeDecl">TypeDecl</a> | <a href="/Declarations%20and%20scope/variable_declarations.html#VarDecl">VarDecl</a> .
<a id="TopLevelDecl">TopLevelDecl</a> = <a href="#Declaration">Declaration</a> | <a href="/Declarations%20and%20scope/function_declarations.html#FunctionDecl">FunctionDecl</a> | <a href="/Declarations%20and%20scope/method_declarations.html#MethodDecl">MethodDecl</a> .
</pre>

선언된 식별자의 *범위*는 해당 식별자가 지정된 상수, 타입, 변수, 함수, 라벨, 또는 패키지를 가리키는 소스 텍스트의 영역이다.

Go는 [블록](/Blocks/)을 사용하여 어휘적 범위(lexically scoped)를 지정한다:

1. [미리 선언된 식별자](/Declarations%20and%20scope/predeclared_identifiers.html)의 범위는 유니버스 블록(universe block)이다.
2. 최상위 레벨(함수 외부)에서 선언된 상수, 타입, 변수, 또는 (메서드를 제외한) 함수를 나타내는 식별자의 범위는 패키지 블록이다.
3. 임포트된 패키지의 패키지 이름에 대한 범위는 해당 임포트 선언을 포함하는 파일의 파일 블록이다.
4. 메서드 리시버, 함수 매개변수, 또는 결과 변수를 나타내는 식별자의 범위는 함수 본문이다.
5. 함수의 타입 매개변수 또는 메서드 리시버에 의해 선언된 타입 매개변수를 나타내는 식별자의 범위는 함수 이름 뒤에서 시작하여 함수 본문의 끝에서 끝난다.
6. 타입의 타입 매개변수를 나타내는 식별자의 범위는 타입 이름 뒤에서 시작하여 TypeSpec의 끝에서 끝난다.
7. 함수 내부에 선언된 상수 또는 변수 식별자의 범위는 ConstSpec 또는 VarSpec(짧은 변수 선언의 경우 ShortVarDecl)의 끝에서 시작하여 이를 포함하는 가장 안쪽 블록의 끝에서 끝난다.
8. 함수 내부에 선언된 타입 식별자의 범위는 TypeSpec의 식별자에서 시작하여 이를 포함하는 가장 안쪽 블록의 끝에서 끝난다.

한 블록에서 선언된 식별자는 내부 블록에서 재선언될 수 있다. 내부 선언의 식별자가 범위 내에 있는 동안에는 내부 선언에 의해 선언된 개체를 나타낸다.

[패키지 절](/Packages/package_clause.html)은 선언이 아니며, 패키지 이름은 어떤 범위에도 나타나지 않는다. 그 목적은 같은 [패키지](/Packages/)에 속하는 파일들을 식별하고 임포트 선언에 사용할 기본 패키지 이름을 지정하는 것이다.
