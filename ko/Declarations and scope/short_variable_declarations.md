# [짧은 변수 선언](#short-variable-declarations)

*짧은 변수 선언*은 다음 구문을 사용한다:

<pre class="ebnf">
<a id="ShortVarDecl">ShortVarDecl</a> = <a href="/Declarations%20and%20scope/constant_declarations.html#IdentifierList">IdentifierList</a> ":=" <a href="/Declarations%20and%20scope/constant_declarations.html#ExpressionList">ExpressionList</a> .
</pre>

이는 초기화 식은 있지만 타입은 없는 일반 [변수 선언](/Declarations%20and%20scope/variable_declarations.html)의 축약형이다:

<pre class="grammar">
"var" IdentifierList "=" ExpressionList .
</pre>

```go
i, j := 0, 10
f := func() int { return 7 }
ch := make(chan int)
r, w, _ := os.Pipe()  // os.Pipe()는 연결된 한 쌍의 File과 에러(있는 경우)를 반환한다
_, y, _ := coord(p)   // coord()는 세 개의 값을 반환한다; y 좌표에만 관심이 있음
```

일반 변수 선언과 달리, 짧은 변수 선언은 같은 블록(또는 블록이 함수 본문인 경우 매개변수 목록)의 앞부분에서 같은 타입으로 이미 선언된 변수를 *재선언*할 수 있으며, 이때 [빈 식별자](/Declarations%20and%20scope/blank_identifier.html)가 아닌 변수 중 적어도 하나는 새로운 것이어야 한다. 결과적으로 재선언은 여러 변수를 다루는 짧은 선언에서만 나타날 수 있다. 재선언은 새로운 변수를 도입하지 않으며, 단순히 원래 변수에 새 값을 할당할 뿐이다. `:=` 왼쪽에 있는 빈 식별자가 아닌 변수 이름들은 [고유](/Declarations%20and%20scope/uniqueness_of_identifiers.html)해야 한다.

```go
field1, offset := nextField(str, 0)
field2, offset := nextField(str, offset)  // offset을 재선언한다
x, y, x := 1, 2, 3                        // 허용되지 않음: :=의 왼쪽에 x가 반복됨
```

짧은 변수 선언은 함수 내부에서만 나타날 수 있다. ["if"](/Statements/if_statements.html), ["for"](/Statements/for_statements.html), 또는 ["switch"](/Statements/switch_statements.html) 문의 초기화 부분과 같은 일부 문맥에서는 지역 임시 변수를 선언하는 데 사용할 수 있다.
