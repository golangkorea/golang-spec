# [소스 파일 구성](#source-file-organization)

각 소스 파일은 해당 파일이 속한 패키지를 정의하는 패키지 절로 시작하며, 그 뒤로 사용하고자 하는 패키지를 선언하는 0개 이상의 임포트 선언이 이어지고, 다시 그 뒤로 함수, 타입, 변수, 상수에 대한 0개 이상의 선언이 이어진다.

<pre class="ebnf">
<a id="SourceFile">SourceFile</a> = <a href="/Packages/package_clause.html#PackageClause">PackageClause</a> ";" { <a href="/Packages/import_declarations.html#ImportDecl">ImportDecl</a> ";" } { <a href="/Declarations%20and%20scope/#TopLevelDecl">TopLevelDecl</a> ";" } .
</pre>
