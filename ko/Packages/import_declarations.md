# [임포트 선언](#import-declarations)

임포트 선언은 해당 선언을 포함하는 소스 파일이 *임포트된* 패키지의 기능에 의존함을 나타내며([§프로그램 초기화와 실행](/Program%20initialization%20and%20execution/)), 그 패키지의 [내보낸](/Declarations%20and%20scope/exported_identifiers.html) 식별자에 접근할 수 있게 한다. 임포트는 접근에 사용할 식별자(PackageName)와 임포트할 패키지를 지정하는 ImportPath를 명시한다.

<pre class="ebnf">
<a id="ImportDecl">ImportDecl</a> = "import" ( <a href="#ImportSpec">ImportSpec</a> | "(" { <a href="#ImportSpec">ImportSpec</a> ";" } ")" ) .
<a id="ImportSpec">ImportSpec</a> = [ "." | <a href="/Packages/package_clause.html#PackageName">PackageName</a> ] <a href="#ImportPath">ImportPath</a> .
<a id="ImportPath">ImportPath</a> = <a href="/Lexical%20elements/string_literals.html#string_lit">string_lit</a> .
</pre>

PackageName은 임포트하는 소스 파일 내에서 해당 패키지의 내보낸 식별자에 접근하기 위해 [한정적 식별자](/Expressions/qualified_identifiers.html)에 사용된다. 이는 [파일 블록](/Blocks/)에 선언된다. PackageName이 생략되면 임포트된 패키지의 [패키지 절](/Packages/package_clause.html)에 지정된 식별자가 기본값으로 사용된다. 이름 대신 명시적으로 마침표(`.`)가 오면, 해당 패키지의 [패키지 블록](/Blocks/)에 선언된 모든 내보낸 식별자들이 임포트하는 소스 파일의 파일 블록에 선언되며 한정자(qualifier) 없이 접근해야 한다.

ImportPath의 해석은 구현에 따라 다르지만, 일반적으로 컴파일된 패키지의 전체 파일 이름의 부분 문자열이며 설치된 패키지 저장소(repository)에 대한 상대 경로일 수 있다.

구현 제한: 컴파일러는 ImportPath를 [유니코드](https://www.unicode.org/versions/Unicode6.3.0/)의 L, M, N, P, S 일반 범주(공백이 없는 그래픽 문자)에 속한 문자만 사용하는 비어 있지 않은 문자열로 제한할 수 있으며, ``!"#$%&'()*,:;<=>?[\]^`{|}`` 문자와 유니코드 대체 문자 U+FFFD도 제외할 수 있다.

패키지 절 `package math`를 포함하고 함수 `Sin`을 내보내며 `"lib/math"`로 식별되는 파일에 설치된 컴파일된 패키지가 있다고 하자. 다음 표는 다양한 형태의 임포트 선언 이후 해당 패키지를 임포트하는 파일에서 `Sin`에 어떻게 접근하는지 보여준다.

<pre class="grammar">
Import declaration          Local name of Sin

import   "lib/math"         math.Sin
import m "lib/math"         m.Sin
import . "lib/math"         Sin
</pre>

임포트 선언은 임포트하는 패키지와 임포트되는 패키지 사이의 의존 관계를 선언한다. 패키지가 직접적 또는 간접적으로 자기 자신을 임포트하거나, 내보낸 식별자를 하나도 참조하지 않으면서 패키지를 직접 임포트하는 것은 허용되지 않는다. 부수 효과(초기화)만을 목적으로 패키지를 임포트하려면 명시적 패키지 이름으로 [빈](/Declarations%20and%20scope/blank_identifier.html) 식별자를 사용한다:

```go
import _ "lib/math"
```
