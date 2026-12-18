# [한정적 식별자](#qualified-identifiers)

*한정적 식별자*는 패키지 이름 접두사로 한정된 식별자이다. 패키지 이름과 식별자 모두 [빈 식별자](/Declarations%20and%20scope/blank_identifier.html)가 아니어야 한다.

<pre class="ebnf">
<a id="QualifiedIdent">QualifiedIdent</a> = <a href="/Packages/package_clause.html#PackageName">PackageName</a> "." <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> .
</pre>

한정적 식별자는 다른 패키지의 식별자에 접근하며, 해당 패키지는 반드시 [임포트되어](/Packages/import_declarations.html) 있어야 한다. 그 식별자는 [내보낸 식별자](/Declarations%20and%20scope/exported_identifiers.html)여야 하고 해당 패키지의 [패키지 블록](/Blocks/)에 선언되어 있어야 한다.

```go
math.Sin // 패키지 math의 Sin 함수를 나타낸다
```
