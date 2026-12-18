# [패키지 절](#package-clause)

패키지 절은 각 소스 파일의 맨 앞에 위치하며 그 파일이 속한 패키지를 정의한다.

<pre class="ebnf">
<a id="PackageClause">PackageClause</a> = "package" <a href="#PackageName">PackageName</a> .
<a id="PackageName">PackageName</a>   = <a href="/Lexical%20elements/identifiers.html#identifier">identifier</a> .
</pre>

PackageName은 [빈 식별자](/Declarations%20and%20scope/blank_identifier.html)여서는 안 된다.

```go
package math
```

같은 PackageName을 공유하는 파일들의 집합이 하나의 패키지 구현을 이룬다. 구현체에 따라 한 패키지에 속한 모든 소스 파일이 동일한 디렉토리에 위치해야 한다고 요구할 수도 있다.
